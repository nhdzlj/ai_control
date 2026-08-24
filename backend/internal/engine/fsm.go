package engine

import (
	"log"
	"sync"
	"time"

	"iot_hub/internal/config"
	"iot_hub/internal/database"
	"iot_hub/internal/model"
)

type DeviceState string

const (
	StateIdle            DeviceState = "IDLE"             // 空闲无人
	StatePendingOccupied DeviceState = "PENDING_OCCUPIED" // 疑似进入(防抖等待)
	StateOccupied        DeviceState = "OCCUPIED"         // 确认占用中
	StatePendingLeave    DeviceState = "PENDING_LEAVE"    // 疑似离开(防抖等待)
)

type SessionContext struct {
	DeviceID        string
	State           DeviceState
	FirstDetectTime time.Time // 首次检测到有人的时间点
	ConfirmedTime   time.Time // 确认为有效占用的时间点
	LastLeaveTime   time.Time // 首次检测到无人离开的时间点
	PowerSource     string
	BatteryLevel    int
	RSSI            int
	LastHeartbeat   time.Time
	leaveTimer      *time.Timer
	enterTimer      *time.Timer
}

type FSMEngine struct {
	mu           sync.RWMutex
	sessions     map[string]*SessionContext
	cfg          *config.Config
	onEventHooks []func(record *model.ToiletRecord)
	onStateHooks []func(status *model.ToiletRealtimeStatus)
}

var GlobalFSM *FSMEngine

func InitFSMEngine(cfg *config.Config) *FSMEngine {
	GlobalFSM = &FSMEngine{
		sessions:     make(map[string]*SessionContext),
		cfg:          cfg,
		onEventHooks: make([]func(record *model.ToiletRecord), 0),
		onStateHooks: make([]func(status *model.ToiletRealtimeStatus), 0),
	}
	return GlobalFSM
}

func (e *FSMEngine) RegisterEventHook(fn func(record *model.ToiletRecord)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onEventHooks = append(e.onEventHooks, fn)
}

func (e *FSMEngine) RegisterStateHook(fn func(status *model.ToiletRealtimeStatus)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onStateHooks = append(e.onStateHooks, fn)
}

func (e *FSMEngine) getOrCreateSession(deviceID string) *SessionContext {
	if sess, ok := e.sessions[deviceID]; ok {
		return sess
	}
	sess := &SessionContext{
		DeviceID:      deviceID,
		State:         StateIdle,
		LastHeartbeat: time.Now(),
		BatteryLevel:  100,
		PowerSource:   "usb",
	}
	e.sessions[deviceID] = sess
	return sess
}

// ProcessPresenceEvent 处理传感器上报的占用/无人状态事件
func (e *FSMEngine) ProcessPresenceEvent(deviceID string, presence bool, battery int, powerSource string, rssi int) {
	e.mu.Lock()
	defer e.mu.Unlock()

	sess := e.getOrCreateSession(deviceID)
	sess.LastHeartbeat = time.Now()
	if battery > 0 {
		sess.BatteryLevel = battery
	}
	if powerSource != "" {
		sess.PowerSource = powerSource
	}
	if rssi != 0 {
		sess.RSSI = rssi
	}

	now := time.Now()
	debounceEnter := time.Duration(e.cfg.Algorithm.DebounceEnterSeconds) * time.Second
	debounceLeave := time.Duration(e.cfg.Algorithm.DebounceLeaveSeconds) * time.Second

	if presence {
		// 收到“有人”信号
		switch sess.State {
		case StateIdle:
			// 从空闲进入疑似有人状态，启动进入防抖定时器
			sess.State = StatePendingOccupied
			sess.FirstDetectTime = now
			sess.enterTimer = time.AfterFunc(debounceEnter, func() {
				e.confirmOccupied(deviceID)
			})
			log.Printf("[FSM][%s] Detected movement -> PENDING_OCCUPIED", deviceID)

		case StatePendingOccupied:
			// 已经在疑似有人防抖中，继续等待定时器确认
			break

		case StatePendingLeave:
			// 之前处于疑似离开倒计时中，但在离开防抖期内又检测到了人 -> 消除离开定时器，恢复为确认占用
			if sess.leaveTimer != nil {
				sess.leaveTimer.Stop()
				sess.leaveTimer = nil
			}
			sess.State = StateOccupied
			log.Printf("[FSM][%s] Regained presence signal -> restored to OCCUPIED (debounce cancel)", deviceID)

		case StateOccupied:
			// 维持占用中
			break
		}
	} else {
		// 收到“无人”信号
		switch sess.State {
		case StatePendingOccupied:
			// 还没达到进入防抖时间人就走了（说明只是门口晃了一下或极短暂路过）
			if sess.enterTimer != nil {
				sess.enterTimer.Stop()
				sess.enterTimer = nil
			}
			duration := int(now.Sub(sess.FirstDetectTime).Seconds())
			log.Printf("[FSM][%s] Presence lost during enter debounce (%ds) -> IDLE", deviceID, duration)
			sess.State = StateIdle

		case StateOccupied:
			// 确认占用中突然无人 -> 进入疑似离开状态，启动离开防抖定时器
			sess.State = StatePendingLeave
			sess.LastLeaveTime = now
			sess.leaveTimer = time.AfterFunc(debounceLeave, func() {
				e.settleSession(deviceID)
			})
			log.Printf("[FSM][%s] Presence lost -> PENDING_LEAVE (waiting %v debounce)", deviceID, debounceLeave)

		case StatePendingLeave:
			// 维持在离开等待中
			break

		case StateIdle:
			// 维持空闲
			break
		}
	}

	e.broadcastStatus(sess)
}

// confirmOccupied 确认有人占用
func (e *FSMEngine) confirmOccupied(deviceID string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	sess, ok := e.sessions[deviceID]
	if !ok || sess.State != StatePendingOccupied {
		return
	}

	sess.State = StateOccupied
	sess.ConfirmedTime = time.Now()
	log.Printf("[FSM][%s] Confirmed -> OCCUPIED since %s", deviceID, sess.FirstDetectTime.Format("15:04:05"))

	e.broadcastStatus(sess)
}

// settleSession 结算如厕会话
func (e *FSMEngine) settleSession(deviceID string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	sess, ok := e.sessions[deviceID]
	if !ok || sess.State != StatePendingLeave {
		return
	}

	startTime := sess.FirstDetectTime
	endTime := sess.LastLeaveTime
	if endTime.Before(startTime) {
		endTime = time.Now()
	}

	durationSeconds := int(endTime.Sub(startTime).Seconds())
	sess.State = StateIdle
	sess.leaveTimer = nil

	// 根据持续时长智能判断类型
	toiletType := "poop"
	if durationSeconds < e.cfg.Algorithm.GlanceMaxSeconds {
		toiletType = "glance" // 路过/误触
	} else if durationSeconds < e.cfg.Algorithm.PeeMaxSeconds {
		toiletType = "pee" // 小便
	} else {
		toiletType = "poop" // 大便
	}

	record := &model.ToiletRecord{
		DeviceID:          deviceID,
		StartTime:         startTime,
		EndTime:           endTime,
		DurationSeconds:   durationSeconds,
		ToiletType:        toiletType,
		RawToiletType:     toiletType,
		IsManualCorrected: false,
		CreatedAt:         time.Now(),
	}

	// 持久化到数据库
	if database.DB != nil {
		if err := database.DB.Create(record).Error; err != nil {
			log.Printf("[FSM][%s] Error saving toilet record: %v", deviceID, err)
		} else {
			log.Printf("[FSM][%s] Saved Toilet Record #%d: Type=%s, Duration=%ds (%s ~ %s)",
				deviceID, record.ID, record.ToiletType, record.DurationSeconds,
				startTime.Format("15:04:05"), endTime.Format("15:04:05"))
		}
	}

	// 触发事件通知
	for _, hook := range e.onEventHooks {
		go hook(record)
	}

	e.broadcastStatus(sess)
}

func (e *FSMEngine) broadcastStatus(sess *SessionContext) {
	status := e.GetRealtimeStatus(sess.DeviceID)
	for _, hook := range e.onStateHooks {
		go hook(status)
	}
}

// GetRealtimeStatus 获取指定设备的实时状态
func (e *FSMEngine) GetRealtimeStatus(deviceID string) *model.ToiletRealtimeStatus {
	sess, ok := e.sessions[deviceID]
	if !ok {
		sess = &SessionContext{
			DeviceID:     deviceID,
			State:        StateIdle,
			BatteryLevel: 100,
			PowerSource:  "usb",
		}
	}

	isOccupied := (sess.State == StateOccupied || sess.State == StatePendingOccupied || sess.State == StatePendingLeave)
	currentDuration := 0
	if isOccupied && !sess.FirstDetectTime.IsZero() {
		currentDuration = int(time.Since(sess.FirstDetectTime).Seconds())
	}

	// 统计今日数据
	todayPee := 0
	todayPoop := 0
	var lastRecord *model.ToiletRecord

	if database.DB != nil {
		todayStart := time.Now().Truncate(24 * time.Hour)
		var peeCount int64
		database.DB.Model(&model.ToiletRecord{}).
			Where("device_id = ? AND toilet_type = ? AND start_time >= ?", deviceID, "pee", todayStart).
			Count(&peeCount)
		todayPee = int(peeCount)

		var poopCount int64
		database.DB.Model(&model.ToiletRecord{}).
			Where("device_id = ? AND toilet_type = ? AND start_time >= ?", deviceID, "poop", todayStart).
			Count(&poopCount)
		todayPoop = int(poopCount)

		var latest model.ToiletRecord
		if err := database.DB.Where("device_id = ? AND toilet_type != ?", deviceID, "glance").
			Order("start_time DESC").First(&latest).Error; err == nil {
			lastRecord = &latest
		}
	}

	return &model.ToiletRealtimeStatus{
		DeviceID:        deviceID,
		IsOccupied:      isOccupied,
		OccupiedSince:   sess.FirstDetectTime,
		CurrentDuration: currentDuration,
		BatteryLevel:    sess.BatteryLevel,
		PowerSource:     sess.PowerSource,
		RSSI:            sess.RSSI,
		IsOnline:        true,
		TodayPeeCount:   todayPee,
		TodayPoopCount:  todayPoop,
		LastRecord:      lastRecord,
	}
}
