/*
 * ESP32-C3 智能如厕健康监测传感器固件
 * 
 * 硬件特性:
 * - 主控: ESP32-C3
 * - 传感器: HLK-LD2410C 毫米波雷达 (OUT引脚 -> GPIO 2) + AM312 PIR (GPIO 3)
 * - 电量检测: GPIO 0 (ADC 分压)
 * - 供电模式: USB / 3.7V 锂电池 (TP4056 管理)
 * - 通信协议: MQTT (物模型标准 Topic)
 */

#include <WiFi.h>
#include <PubSubClient.h>
#include <ArduinoJson.h>

// =================== 1. 用户配置区 ===================
const char* WIFI_SSID     = "YOUR_WIFI_SSID";
const char* WIFI_PASSWORD = "YOUR_WIFI_PASSWORD";

const char* MQTT_BROKER   = "192.168.1.100"; // 你的后端或 EMQX IP
const int   MQTT_PORT     = 1883;
const char* MQTT_USER     = "";
const char* MQTT_PASS     = "";

const char* DEVICE_ID     = "toilet_sensor_01";
const char* PRODUCT_KEY   = "toilet_sensor";

// 引脚定义
#define PIN_RADAR_OUT   2  // HLK-LD2410C OUT 引脚 (有人高电平, 无人低电平)
#define PIN_PIR_OUT     3  // AM312 PIR 引脚
#define PIN_BATTERY_ADC 0  // 电池电压采集分压 ADC 引脚
#define PIN_LED         8  // ESP32-C3 板载指示灯

// =================== 2. 全局变量 ===================
WiFiClient espClient;
PubSubClient mqttClient(espClient);

char topicPropertyUp[128];
char topicEventUp[128];

bool lastPresenceState = false;
unsigned long lastHeartbeatTime = 0;
const unsigned long HEARTBEAT_INTERVAL = 30000; // 30秒常规心跳

// 读取电池电量百分比
int readBatteryPercentage() {
  uint32_t adcRaw = analogReadMilliVolts(PIN_BATTERY_ADC);
  // 分压比为 1:1, 实际电压 = ADC * 2
  float batteryVolts = (adcRaw * 2.0) / 1000.0;
  
  // 3.2V ~ 4.2V 映射为 0% ~ 100%
  if (batteryVolts >= 4.15) return 100;
  if (batteryVolts <= 3.20) return 0;
  int pct = (int)((batteryVolts - 3.20) / (4.20 - 3.20) * 100.0);
  return constrain(pct, 0, 100);
}

// 检查是否为 USB 供电
String getPowerSource(int batteryPct) {
  // 如果电池电压稳定在 4.18V 以上或持续满电通常为 USB 插电中
  return (batteryPct >= 99) ? "usb" : "battery";
}

// =================== 3. MQTT 上报函数 ===================
void reportProperty(bool presence, bool isImmediate = false) {
  if (!mqttClient.connected()) return;

  StaticJsonDocument<256> doc;
  doc["msg_id"] = String(millis());
  doc["timestamp"] = millis() / 1000;
  
  JsonObject params = doc.createNestedObject("params");
  params["presence"] = presence;
  int batPct = readBatteryPercentage();
  params["battery_pct"] = batPct;
  params["power_source"] = getPowerSource(batPct);
  params["rssi"] = WiFi.RSSI();
  params["is_immediate"] = isImmediate;

  char jsonBuffer[256];
  serializeJson(doc, jsonBuffer);
  mqttClient.publish(topicPropertyUp, jsonBuffer);
  
  Serial.printf("[MQTT] Property Published -> Presence: %s, Battery: %d%%\n", 
                presence ? "YES" : "NO", batPct);
}

// =================== 4. 网络与重连 ===================
void setupWiFi() {
  Serial.printf("\nConnecting to Wi-Fi: %s", WIFI_SSID);
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
  while (WiFi.status() != WL_CONNECTED) {
    delay(500);
    Serial.print(".");
    digitalWrite(PIN_LED, !digitalRead(PIN_LED));
  }
  digitalWrite(PIN_LED, LOW);
  Serial.println("\nWiFi Connected! IP: " + WiFi.localIP().toString());
}

void reconnectMQTT() {
  while (!mqttClient.connected()) {
    Serial.print("Connecting to MQTT Broker...");
    String clientId = "ESP32_" + String(DEVICE_ID) + "_" + String(random(0xffff), HEX);
    if (mqttClient.connect(clientId.c_str(), MQTT_USER, MQTT_PASS)) {
      Serial.println("Connected!");
      // 上线立即上报一次初始状态
      reportProperty(digitalRead(PIN_RADAR_OUT) == HIGH, true);
    } else {
      Serial.printf("Failed (rc=%d), retrying in 3s...\n", mqttClient.state());
      delay(3000);
    }
  }
}

// =================== 5. 初始化与主循环 ===================
void setup() {
  Serial.begin(115200);
  delay(1000);
  Serial.println("\n--- ESP32-C3 Toilet Presence Sensor Starting ---");

  pinMode(PIN_RADAR_OUT, INPUT_PULLDOWN);
  pinMode(PIN_PIR_OUT, INPUT_PULLDOWN);
  pinMode(PIN_LED, OUTPUT);
  analogReadResolution(12);

  snprintf(topicPropertyUp, sizeof(topicPropertyUp), "iot/%s/%s/up/property", PRODUCT_KEY, DEVICE_ID);
  snprintf(topicEventUp, sizeof(topicEventUp), "iot/%s/%s/up/event", PRODUCT_KEY, DEVICE_ID);

  setupWiFi();
  mqttClient.setServer(MQTT_BROKER, MQTT_PORT);
}

void loop() {
  if (WiFi.status() != WL_CONNECTED) {
    setupWiFi();
  }
  if (!mqttClient.connected()) {
    reconnectMQTT();
  }
  mqttClient.loop();

  // 1. 毫秒级读取毫米波雷达/PIR状态
  bool currentPresence = (digitalRead(PIN_RADAR_OUT) == HIGH || digitalRead(PIN_PIR_OUT) == HIGH);

  // 2. 状态发生跳变 (无人 -> 有人 或 有人 -> 无人) -> 立即上报 (0延迟)
  if (currentPresence != lastPresenceState) {
    lastPresenceState = currentPresence;
    digitalWrite(PIN_LED, currentPresence ? HIGH : LOW);
    Serial.printf("[Sensor State Changed] Presence is now: %s\n", currentPresence ? "DETECTED" : "VACANT");
    reportProperty(currentPresence, true);
  }

  // 3. 定时心跳上报
  if (millis() - lastHeartbeatTime >= HEARTBEAT_INTERVAL) {
    lastHeartbeatTime = millis();
    reportProperty(currentPresence, false);
  }

  delay(50); // 50ms 采样周期
}
