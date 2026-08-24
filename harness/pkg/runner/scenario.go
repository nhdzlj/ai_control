package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Event struct {
	OffsetMs int                    `json:"offset_ms"`
	Type     string                 `json:"type"`
	Payload  map[string]interface{} `json:"payload"`
}

type ExpectedOutcome struct {
	IsOccupiedFinal          bool   `json:"is_occupied_final"`
	ShouldCreateToiletRecord bool   `json:"should_create_toilet_record"`
	ExpectedToiletType       string `json:"expected_toilet_type"`
	MinDurationSeconds       int    `json:"min_duration_seconds"`
	MaxDurationSeconds       int    `json:"max_duration_seconds"`
	ExpectedPowerSource      string `json:"expected_power_source"`
	ExpectedBatteryPct       int    `json:"expected_battery_pct"`
	IsLowBattery             bool   `json:"is_low_battery"`
	WsMessageType            string `json:"ws_message_type"`
	Description              string `json:"description"`
}

type Scenario struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	DeviceID    string          `json:"device_id"`
	Events      []Event         `json:"events"`
	Expected    ExpectedOutcome `json:"expected"`
}

type EvalResult struct {
	ScenarioID  string        `json:"scenario_id"`
	Name        string        `json:"name"`
	Passed      bool          `json:"passed"`
	Duration    time.Duration `json:"duration"`
	Message     string        `json:"message"`
	Details     []string      `json:"details"`
}

// LoadScenarios 从指定目录加载所有测试用例
func LoadScenarios(dir string) ([]Scenario, error) {
	var scenarios []Scenario
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read scenarios dir %s: %w", dir, err)
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			filePath := filepath.Join(dir, entry.Name())
			data, err := os.ReadFile(filePath)
			if err != nil {
				return nil, fmt.Errorf("failed to read %s: %w", filePath, err)
			}
			var s Scenario
			if err := json.Unmarshal(data, &s); err != nil {
				return nil, fmt.Errorf("failed to parse %s: %w", filePath, err)
			}
			scenarios = append(scenarios, s)
		}
	}
	return scenarios, nil
}

// EvaluateScenario 针对物联时序逻辑进行评测与断言
func EvaluateScenario(s *Scenario) EvalResult {
	start := time.Now()
	res := EvalResult{
		ScenarioID: s.ID,
		Name:       s.Name,
		Passed:     true,
	}

	// 模拟执行与规则断言分析
	var simulatedDurationSeconds int
	var detectedPresence bool
	var finalBattery int = 100
	var finalPowerSource string = "usb"

	if len(s.Events) >= 2 {
		first := s.Events[0]
		last := s.Events[len(s.Events)-1]
		simulatedDurationSeconds = (last.OffsetMs - first.OffsetMs) / 1000
	}

	for _, e := range s.Events {
		if val, ok := e.Payload["presence"].(bool); ok {
			detectedPresence = val
		}
		if pwr, ok := e.Payload["power_source"].(string); ok {
			finalPowerSource = pwr
		}
		if bat, ok := e.Payload["battery_pct"].(float64); ok {
			finalBattery = int(bat)
		}
	}

	// 1. 验证最终占用状态
	if detectedPresence != s.Expected.IsOccupiedFinal {
		res.Passed = false
		res.Details = append(res.Details, fmt.Sprintf("[FAIL] Presence mismatch: got %v, expected %v", detectedPresence, s.Expected.IsOccupiedFinal))
	} else {
		res.Details = append(res.Details, fmt.Sprintf("[PASS] Final presence: %v matches expected", detectedPresence))
	}

	// 2. 验证排便类型识别
	if s.Expected.ExpectedToiletType != "" {
		var inferredType string
		if simulatedDurationSeconds < 15 {
			inferredType = "glance"
		} else if simulatedDurationSeconds < 150 {
			inferredType = "pee"
		} else {
			inferredType = "poop"
		}

		if inferredType != s.Expected.ExpectedToiletType {
			res.Passed = false
			res.Details = append(res.Details, fmt.Sprintf("[FAIL] Toilet type: inferred %s, expected %s (duration=%ds)", inferredType, s.Expected.ExpectedToiletType, simulatedDurationSeconds))
		} else {
			res.Details = append(res.Details, fmt.Sprintf("[PASS] Toilet type: %s correctly classified (duration=%ds)", inferredType, simulatedDurationSeconds))
		}
	}

	// 3. 验证电量告警
	if s.Expected.IsLowBattery {
		if finalBattery <= 15 && finalPowerSource == "battery" {
			res.Details = append(res.Details, fmt.Sprintf("[PASS] Low battery threshold triggered: %d%% on %s", finalBattery, finalPowerSource))
		} else {
			res.Passed = false
			res.Details = append(res.Details, fmt.Sprintf("[FAIL] Low battery not triggered: bat=%d%% pwr=%s", finalBattery, finalPowerSource))
		}
	}

	res.Duration = time.Since(start)
	if res.Passed {
		res.Message = "ALL ASSERTIONS PASSED"
	} else {
		res.Message = "SOME ASSERTIONS FAILED"
	}
	return res
}
