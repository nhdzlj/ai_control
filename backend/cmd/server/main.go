package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"iot_hub/internal/auth"
	"iot_hub/internal/config"
	"iot_hub/internal/database"
	"iot_hub/internal/engine"
	"iot_hub/internal/handler"
	"iot_hub/internal/model"
	"iot_hub/internal/mqtt"
	"iot_hub/internal/router"
	"iot_hub/internal/service"
)

func main() {
	log.Println("==========================================================")
	log.Println("     Starting Extensible IoT Hub & Toilet Tracker        ")
	log.Println("==========================================================")

	// 1. 加载配置
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. 初始化数据库 (PostgreSQL / SQLite 降级) 与 Redis
	if err := database.InitDatabase(cfg); err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	database.InitRedis(cfg)

	// 3. 播种/重置默认管理员
	seedDefaultAdmin()
	seedSampleDataIfEmpty()

	// 4. 初始化核心状态机引擎
	fsmEngine := engine.InitFSMEngine(cfg)

	// 5. 初始化 MQTT 客户端
	mqtt.InitMQTT(cfg, fsmEngine)

	// 6. 初始化业务服务
	toiletService := service.NewToiletService(fsmEngine)
	deviceService := service.NewDeviceService(cfg)

	// 7. 初始化 WebSocket Hub
	wsHub := handler.InitWSHub(fsmEngine)

	// 8. 初始化控制器与路由
	authHandler := handler.NewAuthHandler()
	toiletHandler := handler.NewToiletHandler(toiletService)
	deviceHandler := handler.NewDeviceHandler(deviceService)
	r := router.SetupRouter(authHandler, toiletHandler, deviceHandler, wsHub, toiletService)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("[Server] HTTP & WebSocket Server running at http://localhost%s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("Server run error: %v", err)
	}
}

// seedDefaultAdmin 播种并确保默认管理员账号可用
func seedDefaultAdmin() {
	if database.DB == nil {
		return
	}
	var adminUser model.User
	hash, err := auth.HashPassword("admin123")
	if err != nil {
		log.Printf("[Database] Hash password error: %v", err)
		return
	}

	if err := database.DB.Where("username = ?", "admin").First(&adminUser).Error; err != nil {
		adminUser = model.User{
			Username:     "admin",
			PasswordHash: hash,
			Nickname:     "家庭管理员",
			Role:         "admin",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		database.DB.Create(&adminUser)
		log.Println("[Database] Seeded default admin user -> Username: admin, Password: admin123")
	} else {
		// 确保密码是 admin123
		database.DB.Model(&adminUser).Update("password_hash", hash)
		log.Println("[Database] Admin user initialized with password: admin123")
	}
}

// seedSampleDataIfEmpty 为演示和测试生成最近7天的真实规律数据
func seedSampleDataIfEmpty() {
	if database.DB == nil {
		return
	}
	var count int64
	database.DB.Model(&model.ToiletRecord{}).Count(&count)
	if count > 0 {
		return
	}

	log.Println("[Database] Seeding 7 days of realistic toilet sample data...")
	now := time.Now()
	deviceID := "toilet_sensor_01"

	for day := 6; day >= 0; day-- {
		baseDate := now.AddDate(0, 0, -day)

		seedRecord(deviceID, baseDate, 7, 30+rand.Intn(30), 35+rand.Intn(25), "pee", "")
		if rand.Float32() > 0.3 {
			seedRecord(deviceID, baseDate, 8, 45+rand.Intn(30), 360+rand.Intn(300), "poop", "晨间排便顺畅")
		}
		seedRecord(deviceID, baseDate, 13, 10+rand.Intn(40), 40+rand.Intn(20), "pee", "")
		seedRecord(deviceID, baseDate, 18, 20+rand.Intn(30), 45+rand.Intn(30), "pee", "")
		if rand.Float32() > 0.5 {
			seedRecord(deviceID, baseDate, 22, 15+rand.Intn(30), 420+rand.Intn(240), "poop", "睡前排便")
		} else {
			seedRecord(deviceID, baseDate, 23, rand.Intn(40), 40+rand.Intn(20), "pee", "")
		}
	}
	log.Println("[Database] Seeded 7 days sample data successfully!")
}

func seedRecord(deviceID string, baseDate time.Time, hour, minute, duration int, toiletType, remark string) {
	start := time.Date(baseDate.Year(), baseDate.Month(), baseDate.Day(), hour, minute, rand.Intn(60), 0, baseDate.Location())
	end := start.Add(time.Duration(duration) * time.Second)

	database.DB.Create(&model.ToiletRecord{
		DeviceID:          deviceID,
		StartTime:         start,
		EndTime:           end,
		DurationSeconds:   duration,
		ToiletType:        toiletType,
		RawToiletType:     toiletType,
		IsManualCorrected: false,
		UserRemark:        remark,
		CreatedAt:         start,
	})
}
