package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const ServerURL = "http://localhost:8080/api/v1/toilet"

func main() {
	fmt.Println("==========================================================")
	fmt.Println("     IoT Toilet Sensor Virtual Hardware Simulator        ")
	fmt.Println("==========================================================")
	fmt.Println("1. 模拟一次正常小便 (持续 40 秒)")
	fmt.Println("2. 模拟一次正常大便 (持续 360 秒 / 6分钟)")
	fmt.Println("3. 模拟一次洗手路过/误触 (持续 8 秒)")
	fmt.Println("4. 实时交互模式: 模拟人坐下占用")
	fmt.Println("5. 实时交互模式: 模拟人起身离开")
	fmt.Println("==========================================================")

	// 默认自动触发一次测试连通性
	testConnection()
}

func testConnection() {
	resp, err := http.Get(ServerURL + "/realtime")
	if err != nil {
		fmt.Printf("[Simulator] Server not running yet: %v\n", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("[Simulator] Connected to server successfully! Current Status:\n%s\n", string(body))
}

func simulateSession(durationSeconds int, desc string) {
	fmt.Printf("[Simulator] Triggering simulated session: %s (%d seconds)...\n", desc, durationSeconds)
	reqBody, _ := json.Marshal(map[string]interface{}{
		"device_id":        "toilet_sensor_01",
		"duration_seconds": durationSeconds,
	})

	resp, err := http.Post(ServerURL+"/simulate", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		fmt.Printf("[Simulator] Error: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("[Simulator] Session created successfully!")
}

func setPresence(presence bool) {
	stateStr := "有人占用"
	if !presence {
		stateStr = "无人离开"
	}
	fmt.Printf("[Simulator] Setting sensor state -> %s ...\n", stateStr)

	reqBody, _ := json.Marshal(map[string]interface{}{
		"device_id": "toilet_sensor_01",
		"presence":  presence,
	})

	resp, err := http.Post(ServerURL+"/simulate", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		fmt.Printf("[Simulator] Error: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("[Simulator] State updated successfully!")
}
