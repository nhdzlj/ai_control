package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ai_control_harness/pkg/mock"
	"ai_control_harness/pkg/runner"
	"ai_control_harness/pkg/scaffolder"
)

func printBanner() {
	fmt.Println("================================================================")
	fmt.Println("   AI-Harness: IoT & Middle-Platform Eval & Scaffolding Engine")
	fmt.Println("================================================================")
}

func printHelp() {
	fmt.Println("Usage: harness <command> [arguments]")
	fmt.Println()
	fmt.Println("Available Commands:")
	fmt.Println("  run-eval [dir]              运行金标准测试场景并输出自动化评测报告")
	fmt.Println("  mock-device <id> [product]  创建虚拟传感器设备并生成物模型测试消息")
	fmt.Println("  scaffold <Name> <Desc>      为新需求自动生成后端四层代码骨架")
	fmt.Println("  help                        查看帮助信息")
}

func main() {
	printBanner()
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cmd := os.Args[1]
	switch cmd {
	case "run-eval":
		scenarioDir := "harness/scenarios"
		if len(os.Args) >= 3 {
			scenarioDir = os.Args[2]
		}
		scenarios, err := runner.LoadScenarios(scenarioDir)
		if err != nil {
			fmt.Printf("❌ Failed to load scenarios: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("🚀 Loaded %d golden scenarios from '%s'. Starting evaluation...\n\n", len(scenarios), scenarioDir)
		passedCount := 0
		for idx, sc := range scenarios {
			res := runner.EvaluateScenario(&sc)
			statusIcon := "✅"
			if !res.Passed {
				statusIcon = "❌"
			} else {
				passedCount++
			}
			fmt.Printf("[%d/%d] %s [%s] %s\n", idx+1, len(scenarios), statusIcon, res.ScenarioID, res.Name)
			for _, detail := range res.Details {
				fmt.Printf("    • %s\n", detail)
			}
			fmt.Println()
		}

		score := (float64(passedCount) / float64(len(scenarios))) * 100
		fmt.Println("----------------------------------------------------------------")
		fmt.Printf("📊 EVALUATION SCORECARD: %d/%d Passed (%.1f%%)\n", passedCount, len(scenarios), score)
		if passedCount == len(scenarios) {
			fmt.Println("🎉 ALL GOLDEN SCENARIOS PASSED! Code conforms to IoT FSM & middle-platform specs.")
		} else {
			fmt.Println("⚠️ SOME SCENARIOS FAILED! Please review failure details above.")
			os.Exit(1)
		}

	case "mock-device":
		devID := "toilet_sensor_01"
		prodKey := "toilet_sensor"
		if len(os.Args) >= 3 {
			devID = os.Args[2]
		}
		if len(os.Args) >= 4 {
			prodKey = os.Args[3]
		}
		dev := mock.NewVirtualDevice(devID, prodKey)
		payload, _ := dev.GeneratePropertyMessage(true, 95, "usb")
		fmt.Printf("✨ Spawned Virtual Device: [%s] (ProductKey: %s)\n", dev.ID, dev.ProductKey)
		fmt.Printf("📡 Simulated MQTT Topic: %s\n", dev.Topic())
		fmt.Printf("📦 Sample Property Payload:\n%s\n", string(payload))

	case "scaffold":
		if len(os.Args) < 3 {
			fmt.Println("Usage: harness scaffold <FeatureName> [Description]")
			os.Exit(1)
		}
		name := os.Args[2]
		desc := "新增中台业务模块"
		if len(os.Args) >= 4 {
			desc = strings.Join(os.Args[3:], " ")
		}
		rootDir, _ := os.Getwd()
		// 如果当前在 harness 目录下，向上找根目录
		if filepath.Base(rootDir) == "harness" {
			rootDir = filepath.Dir(rootDir)
		}

		err := scaffolder.GenerateBackendFeature(rootDir, scaffolder.FeatureOptions{
			Name:        name,
			Description: desc,
		})
		if err != nil {
			fmt.Printf("❌ Failed to scaffold feature: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("🎉 Successfully scaffolded new feature '%s' (%s)!\n", name, desc)
		fmt.Println("Created files:")
		fmt.Printf("  • backend/internal/model/%s.go\n", strings.ToLower(name))
		fmt.Printf("  • backend/internal/service/%s_service.go\n", strings.ToLower(name))
		fmt.Printf("  • backend/internal/handler/%s_handler.go\n", strings.ToLower(name))

	case "help":
		printHelp()

	default:
		fmt.Printf("Unknown command: %s\n", cmd)
		printHelp()
		os.Exit(1)
	}
}
