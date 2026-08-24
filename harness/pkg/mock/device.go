package mock

import (
	"encoding/json"
	"fmt"
	"time"
)

type VirtualDevice struct {
	ID          string `json:"id"`
	ProductKey  string `json:"product_key"`
	PowerSource string `json:"power_source"`
	BatteryPct  int    `json:"battery_pct"`
	IsOccupied  bool   `json:"is_occupied"`
}

func NewVirtualDevice(id string, productKey string) *VirtualDevice {
	return &VirtualDevice{
		ID:          id,
		ProductKey:  productKey,
		PowerSource: "usb",
		BatteryPct:  100,
		IsOccupied:  false,
	}
}

// GeneratePropertyMessage 生成物模型属性上报 JSON
func (d *VirtualDevice) GeneratePropertyMessage(presence bool, batteryPct int, powerSource string) ([]byte, error) {
	d.IsOccupied = presence
	d.BatteryPct = batteryPct
	d.PowerSource = powerSource

	msg := map[string]interface{}{
		"msg_id":    fmt.Sprintf("mock-msg-%d", time.Now().UnixNano()),
		"timestamp": time.Now().Unix(),
		"params": map[string]interface{}{
			"presence":     presence,
			"power_source": powerSource,
			"battery_pct":  batteryPct,
			"rssi":         -60,
		},
	}
	return json.Marshal(msg)
}

// Topic 获取默认上报 Topic
func (d *VirtualDevice) Topic() string {
	return fmt.Sprintf("iot/%s/%s/up/property", d.ProductKey, d.ID)
}
