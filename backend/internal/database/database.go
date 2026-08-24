package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"iot_hub/internal/config"
	"iot_hub/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB    *gorm.DB
	RDB   *redis.Client
	IsMem bool // 是否处于内存/本地降级模式
)

func InitDatabase(cfg *config.Config) error {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=Asia/Shanghai",
		cfg.Database.Host,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Dbname,
		cfg.Database.Port,
		cfg.Database.SSLMode,
	)

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		log.Printf("[Database] PostgreSQL connection failed (%v). Falling back to local SQLite embedded database for local dev...", err)
		DB, err = gorm.Open(sqlite.Open("iot_hub.db"), gormConfig)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		log.Println("[Database] Using embedded SQLite database (iot_hub.db)")
	} else {
		log.Println("[Database] Successfully connected to PostgreSQL!")
	}

	sqlDB, err := DB.DB()
	if err == nil {
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(100)
		sqlDB.SetConnMaxLifetime(time.Hour)
	}

	// 自动迁移表结构
	if err := DB.AutoMigrate(
		&model.User{},
		&model.Device{},
		&model.ToiletRecord{},
		&model.DeviceLog{},
		&model.SysConfig{},
	); err != nil {
		return fmt.Errorf("auto migrate failed: %w", err)
	}

	// 注入默认设备（如果表为空）
	var count int64
	DB.Model(&model.Device{}).Count(&count)
	if count == 0 {
		defaultDevice := model.Device{
			ID:              "toilet_sensor_01",
			ProductKey:      "toilet_sensor",
			Name:            "主卧卫生间马桶传感器",
			IsOnline:        true,
			PowerType:       "dual",
			BatteryLevel:    100,
			FirmwareVersion: "v1.0.0",
			Location:        "主卧卫生间",
			LastSeenAt:      time.Now(),
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		DB.Create(&defaultDevice)
		log.Println("[Database] Seeded default toilet sensor device (toilet_sensor_01)")
	}

	return nil
}

func InitRedis(cfg *config.Config) {
	RDB = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := RDB.Ping(ctx).Err(); err != nil {
		log.Printf("[Redis] Redis not reachable (%v). System will operate with in-memory state caching.", err)
		RDB = nil
	} else {
		log.Println("[Redis] Successfully connected to Redis!")
	}
}
