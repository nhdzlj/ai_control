package service

import (
	"encoding/json"
	"time"

	"iot_hub/internal/config"
	"iot_hub/internal/database"
	"iot_hub/internal/model"
)

type DeviceService struct {
	cfg *config.Config
}

func NewDeviceService(cfg *config.Config) *DeviceService {
	return &DeviceService{cfg: cfg}
}

func (s *DeviceService) ListDevices() ([]model.Device, error) {
	var devices []model.Device
	err := database.DB.Order("created_at DESC").Find(&devices).Error
	return devices, err
}

func (s *DeviceService) GetDevice(id string) (*model.Device, error) {
	var dev model.Device
	err := database.DB.First(&dev, "id = ?", id).Error
	return &dev, err
}

func (s *DeviceService) SaveDevice(dev *model.Device) error {
	var count int64
	database.DB.Model(&model.Device{}).Where("id = ?", dev.ID).Count(&count)
	if count == 0 {
		dev.CreatedAt = time.Now()
		dev.UpdatedAt = time.Now()
		return database.DB.Create(dev).Error
	}
	dev.UpdatedAt = time.Now()
	return database.DB.Save(dev).Error
}

func (s *DeviceService) DeleteDevice(id string) error {
	return database.DB.Delete(&model.Device{}, "id = ?", id).Error
}

func (s *DeviceService) GetDeviceLogs(deviceID string, limit int) ([]model.DeviceLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var logs []model.DeviceLog
	err := database.DB.Where("device_id = ?", deviceID).Order("created_at DESC").Limit(limit).Find(&logs).Error
	return logs, err
}

// GetSysConfig 获取配置
func (s *DeviceService) GetAlgorithmConfig() config.AlgorithmConfig {
	return s.cfg.Algorithm
}

// UpdateAlgorithmConfig 动态修改配置
func (s *DeviceService) UpdateAlgorithmConfig(newCfg config.AlgorithmConfig) error {
	s.cfg.Algorithm = newCfg
	bytes, _ := json.Marshal(newCfg)
	var sysCfg model.SysConfig
	sysCfg.Key = "algorithm_config"
	sysCfg.Value = string(bytes)
	sysCfg.Description = "如厕判断时序与阈值配置"
	sysCfg.UpdatedAt = time.Now()
	return database.DB.Save(&sysCfg).Error
}
