package service

import (
	"fmt"
	"time"

	"iot_hub/internal/database"
	"iot_hub/internal/engine"
	"iot_hub/internal/model"
)

type ToiletService struct {
	fsm *engine.FSMEngine
}

func NewToiletService(fsm *engine.FSMEngine) *ToiletService {
	return &ToiletService{fsm: fsm}
}

// GetRealtimeStatus 获取实时状态
func (s *ToiletService) GetRealtimeStatus(deviceID string) *model.ToiletRealtimeStatus {
	return s.fsm.GetRealtimeStatus(deviceID)
}

// QueryRecords 分页查询流水
func (s *ToiletService) QueryRecords(deviceID, toiletType string, startDate, endDate string, page, pageSize int) ([]model.ToiletRecord, int64, error) {
	var records []model.ToiletRecord
	var total int64

	db := database.DB.Model(&model.ToiletRecord{})
	if deviceID != "" {
		db = db.Where("device_id = ?", deviceID)
	}
	if toiletType != "" && toiletType != "all" {
		db = db.Where("toilet_type = ?", toiletType)
	} else {
		// 默认不显示 glance 误触，除非显式查询
		db = db.Where("toilet_type != ?", "glance")
	}

	if startDate != "" {
		if t, err := time.Parse("2006-01-02", startDate); err == nil {
			db = db.Where("start_time >= ?", t)
		}
	}
	if endDate != "" {
		if t, err := time.Parse("2006-01-02", endDate); err == nil {
			db = db.Where("start_time < ?", t.Add(24*time.Hour))
		}
	}

	db.Count(&total)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := db.Order("start_time DESC").Offset(offset).Limit(pageSize).Find(&records).Error
	return records, total, err
}

// UpdateRecord 修正如厕记录
func (s *ToiletService) UpdateRecord(id uint, toiletType, remark string) (*model.ToiletRecord, error) {
	var record model.ToiletRecord
	if err := database.DB.First(&record, id).Error; err != nil {
		return nil, fmt.Errorf("record not found: %w", err)
	}

	updates := map[string]interface{}{
		"is_manual_corrected": true,
	}
	if toiletType != "" {
		updates["toilet_type"] = toiletType
	}
	if remark != "" {
		updates["user_remark"] = remark
	}

	if err := database.DB.Model(&record).Updates(updates).Error; err != nil {
		return nil, err
	}

	database.DB.First(&record, id)
	return &record, nil
}

// DeleteRecord 删除记录
func (s *ToiletService) DeleteRecord(id uint) error {
	return database.DB.Delete(&model.ToiletRecord{}, id).Error
}

// GetStatistics 获取多维统计数据 (最近N天)
func (s *ToiletService) GetStatistics(deviceID string, days int) (*model.ToiletStatisticsResponse, error) {
	if days <= 0 {
		days = 7
	}
	startTime := time.Now().AddDate(0, 0, -days).Truncate(24 * time.Hour)

	var records []model.ToiletRecord
	db := database.DB.Where("start_time >= ? AND toilet_type != ?", startTime, "glance")
	if deviceID != "" {
		db = db.Where("device_id = ?", deviceID)
	}
	if err := db.Find(&records).Error; err != nil {
		return nil, err
	}

	peeCount := 0
	poopCount := 0
	totalPeeSeconds := 0
	totalPoopSeconds := 0
	hourlyDist := make([]int, 24)
	dailyMap := make(map[string]*model.DailySummary)

	// 初始化过去 N 天日期
	for i := 0; i < days; i++ {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		dailyMap[d] = &model.DailySummary{Date: d}
	}

	for _, r := range records {
		hour := r.StartTime.Hour()
		if hour >= 0 && hour < 24 {
			hourlyDist[hour]++
		}

		dateKey := r.StartTime.Format("2006-01-02")
		summary, exists := dailyMap[dateKey]
		if !exists {
			summary = &model.DailySummary{Date: dateKey}
			dailyMap[dateKey] = summary
		}

		summary.TotalDuration += r.DurationSeconds

		if r.ToiletType == "pee" {
			peeCount++
			totalPeeSeconds += r.DurationSeconds
			summary.PeeCount++
		} else if r.ToiletType == "poop" {
			poopCount++
			totalPoopSeconds += r.DurationSeconds
			summary.PoopCount++
		}
	}

	avgPee := 0
	if peeCount > 0 {
		avgPee = totalPeeSeconds / peeCount
	}
	avgPoop := 0
	if poopCount > 0 {
		avgPoop = totalPoopSeconds / poopCount
	}

	// 转换为有序切片 (按日期升序)
	dailyTrends := make([]model.DailySummary, 0, days)
	for i := days - 1; i >= 0; i-- {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		if sum, ok := dailyMap[d]; ok {
			dailyTrends = append(dailyTrends, *sum)
		}
	}

	return &model.ToiletStatisticsResponse{
		TotalVisits:        peeCount + poopCount,
		PeeCount:           peeCount,
		PoopCount:          poopCount,
		AveragePeeSeconds:  avgPee,
		AveragePoopSeconds: avgPoop,
		HourlyDistribution: hourlyDist,
		DailyTrends:        dailyTrends,
	}, nil
}

// SimulateEvent 模拟传感器事件 (便于开发调试与测试)
func (s *ToiletService) SimulateEvent(deviceID string, presence bool, durationSeconds int) {
	if deviceID == "" {
		deviceID = "toilet_sensor_01"
	}
	if durationSeconds > 0 {
		// 一次性快速模拟一次完整的上厕所记录
		startTime := time.Now().Add(-time.Duration(durationSeconds) * time.Second)
		endTime := time.Now()
		toiletType := "poop"
		if durationSeconds < 15 {
			toiletType = "glance"
		} else if durationSeconds < 150 {
			toiletType = "pee"
		}
		record := model.ToiletRecord{
			DeviceID:        deviceID,
			StartTime:       startTime,
			EndTime:         endTime,
			DurationSeconds: durationSeconds,
			ToiletType:      toiletType,
			RawToiletType:   toiletType,
			CreatedAt:       time.Now(),
		}
		database.DB.Create(&record)
	} else {
		s.fsm.ProcessPresenceEvent(deviceID, presence, 95, "usb", -55)
	}
}
