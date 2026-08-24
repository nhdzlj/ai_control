package mqtt

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"iot_hub/internal/config"
	"iot_hub/internal/database"
	"iot_hub/internal/engine"
	"iot_hub/internal/model"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTTClient struct {
	client mqtt.Client
	cfg    *config.Config
	fsm    *engine.FSMEngine
}

var GlobalMQTT *MQTTClient

func InitMQTT(cfg *config.Config, fsm *engine.FSMEngine) *MQTTClient {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(cfg.MQTT.Broker)
	opts.SetClientID(fmt.Sprintf("%s_%d", cfg.MQTT.ClientID, time.Now().UnixNano()%10000))
	if cfg.MQTT.Username != "" {
		opts.SetUsername(cfg.MQTT.Username)
		opts.SetPassword(cfg.MQTT.Password)
	}
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(5 * time.Second)
	opts.SetKeepAlive(30 * time.Second)

	mqttClient := &MQTTClient{
		cfg: cfg,
		fsm: fsm,
	}

	opts.SetOnConnectHandler(func(c mqtt.Client) {
		log.Printf("[MQTT] Connected to broker: %s. Subscribing to: %s", cfg.MQTT.Broker, cfg.MQTT.TopicSub)
		if token := c.Subscribe(cfg.MQTT.TopicSub, 1, mqttClient.handleMessage); token.Wait() && token.Error() != nil {
			log.Printf("[MQTT] Subscribe error: %v", token.Error())
		} else {
			log.Printf("[MQTT] Successfully subscribed to topic: %s", cfg.MQTT.TopicSub)
		}
	})

	opts.SetConnectionLostHandler(func(c mqtt.Client, err error) {
		log.Printf("[MQTT] Connection lost: %v. Reconnecting...", err)
	})

	client := mqtt.NewClient(opts)
	mqttClient.client = client

	// 异步尝试连接，不阻塞系统启动
	go func() {
		log.Printf("[MQTT] Connecting to broker at %s ...", cfg.MQTT.Broker)
		if token := client.Connect(); token.Wait() && token.Error() != nil {
			log.Printf("[MQTT] Initial connection failed: %v. Background auto-reconnector will keep retrying.", token.Error())
		}
	}()

	GlobalMQTT = mqttClient
	return mqttClient
}

// handleMessage 解析物模型上报消息
// Topic 规范: iot/{product_key}/{device_id}/up/property 或 /event
func (m *MQTTClient) handleMessage(client mqtt.Client, msg mqtt.Message) {
	topic := msg.Topic()
	payload := msg.Payload()
	log.Printf("[MQTT] Received message on [%s]: %s", topic, string(payload))

	parts := strings.Split(topic, "/")
	if len(parts) < 5 {
		return
	}

	productKey := parts[1]
	deviceID := parts[2]
	messageType := parts[4] // property 或 event

	// 记录原始日志
	if database.DB != nil {
		database.DB.Create(&model.DeviceLog{
			DeviceID:  deviceID,
			LogType:   messageType,
			Payload:   string(payload),
			CreatedAt: time.Now(),
		})
	}

	// 更新设备最后心跳与在线状态
	m.updateDeviceHeartbeat(deviceID, productKey)

	// 解析属性上报
	if messageType == "property" {
		var propMsg model.MQTTPropertyMessage
		if err := json.Unmarshal(payload, &propMsg); err != nil {
			log.Printf("[MQTT] Failed to decode property json: %v", err)
			return
		}

		// 提取关键参数
		presence := false
		if v, ok := propMsg.Params["presence"].(bool); ok {
			presence = v
		}

		battery := 100
		if v, ok := propMsg.Params["battery_pct"].(float64); ok {
			battery = int(v)
		}

		powerSource := "usb"
		if v, ok := propMsg.Params["power_source"].(string); ok {
			powerSource = v
		}

		rssi := -60
		if v, ok := propMsg.Params["rssi"].(float64); ok {
			rssi = int(v)
		}

		// 驱动如厕 FSM 状态机进行防抖判定与会话管理
		m.fsm.ProcessPresenceEvent(deviceID, presence, battery, powerSource, rssi)
	}
}

func (m *MQTTClient) updateDeviceHeartbeat(deviceID, productKey string) {
	if database.DB == nil {
		return
	}
	var dev model.Device
	if err := database.DB.Where("id = ?", deviceID).First(&dev).Error; err != nil {
		// 自动注册新发现的设备
		dev = model.Device{
			ID:              deviceID,
			ProductKey:      productKey,
			Name:            fmt.Sprintf("智能传感器 (%s)", deviceID),
			IsOnline:        true,
			LastSeenAt:      time.Now(),
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
			FirmwareVersion: "v1.0.0",
		}
		database.DB.Create(&dev)
		log.Printf("[Device] Auto-registered new IoT device: %s (%s)", deviceID, productKey)
	} else {
		database.DB.Model(&dev).Updates(map[string]interface{}{
			"is_online":    true,
			"last_seen_at": time.Now(),
			"updated_at":   time.Now(),
		})
	}
}

func (m *MQTTClient) Publish(topic string, payload interface{}) error {
	if m.client == nil || !m.client.IsConnected() {
		return fmt.Errorf("mqtt client not connected")
	}
	bytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	token := m.client.Publish(topic, 1, false, bytes)
	token.Wait()
	return token.Error()
}
