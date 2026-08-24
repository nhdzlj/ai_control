package handler

import (
	"net/http"
	"strconv"

	"iot_hub/internal/service"

	"github.com/gin-gonic/gin"
)

type ToiletHandler struct {
	toiletService *service.ToiletService
}

func NewToiletHandler(ts *service.ToiletService) *ToiletHandler {
	return &ToiletHandler{toiletService: ts}
}

// GetRealtime 获取实时占用状态与今日概览
func (h *ToiletHandler) GetRealtime(c *gin.Context) {
	deviceID := c.DefaultQuery("device_id", "toilet_sensor_01")
	status := h.toiletService.GetRealtimeStatus(deviceID)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": status})
}

// GetRecords 分页查询如厕记录
func (h *ToiletHandler) GetRecords(c *gin.Context) {
	deviceID := c.Query("device_id")
	toiletType := c.DefaultQuery("toilet_type", "all")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	records, total, err := h.toiletService.QueryRecords(deviceID, toiletType, startDate, endDate, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": gin.H{
			"list":      records,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// UpdateRecord 手动修正记录 (大小便互改或加备注)
func (h *ToiletHandler) UpdateRecord(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid record id"})
		return
	}

	var req struct {
		ToiletType string `json:"toilet_type"`
		Remark     string `json:"user_remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	updated, err := h.toiletService.UpdateRecord(uint(id), req.ToiletType, req.Remark)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "updated successfully", "data": updated})
}

// DeleteRecord 删除记录
func (h *ToiletHandler) DeleteRecord(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid record id"})
		return
	}

	if err := h.toiletService.DeleteRecord(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "deleted successfully"})
}

// GetStatistics 获取多维统计报表
func (h *ToiletHandler) GetStatistics(c *gin.Context) {
	deviceID := c.Query("device_id")
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))

	stats, err := h.toiletService.GetStatistics(deviceID, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": stats})
}

// Simulate 模拟事件 (便于无物理传感器时一键触发体验)
func (h *ToiletHandler) Simulate(c *gin.Context) {
	var req struct {
		DeviceID        string `json:"device_id"`
		Presence        bool   `json:"presence"`
		DurationSeconds int    `json:"duration_seconds"` // 如果大于0，直接生成一条完整历史记录
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	h.toiletService.SimulateEvent(req.DeviceID, req.Presence, req.DurationSeconds)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "event simulated successfully"})
}
