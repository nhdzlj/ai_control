package model

import (
	"time"
)

// User 用户表
type User struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	Nickname     string    `gorm:"size:64" json:"nickname"`
	Role         string    `gorm:"size:32;default:'admin'" json:"role"` // admin, member
	Avatar       string    `gorm:"size:255" json:"avatar"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Device IoT 设备元数据表
type Device struct {
	ID              string    `gorm:"primaryKey;size:64" json:"id"`
	ProductKey      string    `gorm:"size:32;not null;index" json:"product_key"` // 如: toilet_sensor, env_sensor
	Name            string    `gorm:"size:64;not null" json:"name"`
	Secret          string    `gorm:"size:64" json:"secret,omitempty"`
	IsOnline        bool      `gorm:"default:false" json:"is_online"`
	PowerType       string    `gorm:"size:16;default:'dual'" json:"power_type"` // battery, usb, dual
	BatteryLevel    int       `gorm:"default:100" json:"battery_level"`         // 0~100
	FirmwareVersion string    `gorm:"size:32" json:"firmware_version"`
	Location        string    `gorm:"size:64" json:"location"` // 如: 主卧卫生间马桶
	LastSeenAt      time.Time `json:"last_seen_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ToiletRecord 如厕健康记录表
type ToiletRecord struct {
	ID                uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	DeviceID          string    `gorm:"size:64;index;not null" json:"device_id"`
	StartTime         time.Time `gorm:"index;not null" json:"start_time"`
	EndTime           time.Time `gorm:"not null" json:"end_time"`
	DurationSeconds   int       `gorm:"not null" json:"duration_seconds"`       // 持续秒数
	ToiletType        string    `gorm:"size:16;index;not null" json:"toilet_type"` // pee (小便), poop (大便), glance (路过/误触)
	RawToiletType     string    `gorm:"size:16" json:"raw_toilet_type"`         // 初始算法判断类型
	IsManualCorrected bool      `gorm:"default:false" json:"is_manual_corrected"`
	UserRemark        string    `gorm:"type:text" json:"user_remark"` // 便秘、腹泻、健康等
	CreatedAt         time.Time `json:"created_at"`
}

// DeviceLog 原始上报日志表
type DeviceLog struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	DeviceID  string    `gorm:"size:64;index;not null" json:"device_id"`
	LogType   string    `gorm:"size:16;not null" json:"log_type"` // property, event, status
	Payload   string    `gorm:"type:text;not null" json:"payload"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

// SysConfig 系统动态配置表
type SysConfig struct {
	Key         string    `gorm:"primaryKey;size:64" json:"key"`
	Value       string    `gorm:"type:text;not null" json:"value"`
	Description string    `gorm:"type:text" json:"description"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// MQTTPropertyMessage 物模型属性上报消息结构
type MQTTPropertyMessage struct {
	MsgID     string                 `json:"msg_id"`
	Timestamp int64                  `json:"timestamp"`
	Params    map[string]interface{} `json:"params"`
}

// ToiletRealtimeStatus 实时马桶状态 (推送到前端与小程序)
type ToiletRealtimeStatus struct {
	DeviceID        string    `json:"device_id"`
	IsOccupied      bool      `json:"is_occupied"`       // 当前是否有人占用
	OccupiedSince   time.Time `json:"occupied_since"`    // 开始占用时间
	CurrentDuration int       `json:"current_duration"`  // 当前占用持续秒数
	BatteryLevel    int       `json:"battery_level"`     // 电量
	PowerSource     string    `json:"power_source"`      // usb 或 battery
	RSSI            int       `json:"rssi"`              // Wi-Fi 信号强度
	IsOnline        bool      `json:"is_online"`
	TodayPeeCount   int       `json:"today_pee_count"`   // 今日小便次数
	TodayPoopCount  int       `json:"today_poop_count"`  // 今日大便次数
	LastRecord      *ToiletRecord `json:"last_record,omitempty"`
}

// ToiletStatisticsResponse 统计响应结构
type ToiletStatisticsResponse struct {
	TotalVisits       int            `json:"total_visits"`
	PeeCount          int            `json:"pee_count"`
	PoopCount         int            `json:"poop_count"`
	AveragePeeSeconds int            `json:"average_pee_seconds"`
	AveragePoopSeconds int           `json:"average_poop_seconds"`
	HourlyDistribution []int         `json:"hourly_distribution"` // 24小时分布 (0~23点)
	DailyTrends       []DailySummary `json:"daily_trends"`
}

type DailySummary struct {
	Date      string `json:"date"` // YYYY-MM-DD
	PeeCount  int    `json:"pee_count"`
	PoopCount int    `json:"poop_count"`
	TotalDuration int `json:"total_duration"` // 秒
}
