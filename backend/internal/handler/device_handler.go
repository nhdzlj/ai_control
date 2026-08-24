package handler

import (
	"net/http"
	"strconv"

	"iot_hub/internal/config"
	"iot_hub/internal/model"
	"iot_hub/internal/service"

	"github.com/gin-gonic/gin"
)

type DeviceHandler struct {
	deviceService *service.DeviceService
}

func NewDeviceHandler(ds *service.DeviceService) *DeviceHandler {
	return &DeviceHandler{deviceService: ds}
}

func (h *DeviceHandler) ListDevices(c *gin.Context) {
	devices, err := h.deviceService.ListDevices()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": devices})
}

func (h *DeviceHandler) GetDevice(c *gin.Context) {
	id := c.Param("id")
	dev, err := h.deviceService.GetDevice(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "device not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": dev})
}

func (h *DeviceHandler) SaveDevice(c *gin.Context) {
	var dev model.Device
	if err := c.ShouldBindJSON(&dev); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	if err := h.deviceService.SaveDevice(&dev); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "saved successfully", "data": dev})
}

func (h *DeviceHandler) DeleteDevice(c *gin.Context) {
	id := c.Param("id")
	if err := h.deviceService.DeleteDevice(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "deleted successfully"})
}

func (h *DeviceHandler) GetDeviceLogs(c *gin.Context) {
	id := c.Param("id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	logs, err := h.deviceService.GetDeviceLogs(id, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": logs})
}

func (h *DeviceHandler) GetAlgorithmConfig(c *gin.Context) {
	cfg := h.deviceService.GetAlgorithmConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": cfg})
}

func (h *DeviceHandler) UpdateAlgorithmConfig(c *gin.Context) {
	var req config.AlgorithmConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	if err := h.deviceService.UpdateAlgorithmConfig(req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "config updated successfully", "data": req})
}
