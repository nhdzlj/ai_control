package scaffolder

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type FeatureOptions struct {
	Name        string // e.g. "EnvTracker" or "ExportRecord"
	ModuleLower string // e.g. "env_tracker"
	Description string // e.g. "环境温湿度监测服务"
}

// GenerateBackendFeature 生成后端四层脚手架文件
func GenerateBackendFeature(rootDir string, opt FeatureOptions) error {
	opt.ModuleLower = strings.ToLower(opt.Name)

	// 1. 生成 Model 骨架
	modelPath := filepath.Join(rootDir, "backend", "internal", "model", fmt.Sprintf("%s.go", opt.ModuleLower))
	modelContent := fmt.Sprintf(`package model

import "time"

// %s %s 实体模型
type %s struct {
	ID        uint      `+"`gorm:\"primaryKey;autoIncrement\" json:\"id\"`"+`
	DeviceID  string    `+"`gorm:\"size:64;index;not null\" json:\"device_id\"`"+`
	CreatedAt time.Time `+"`json:\"created_at\"`"+`
	UpdatedAt time.Time `+"`json:\"updated_at\"`"+`
}
`, opt.Name, opt.Description, opt.Name)

	if err := os.WriteFile(modelPath, []byte(modelContent), 0644); err != nil {
		return fmt.Errorf("failed to create model file: %w", err)
	}

	// 2. 生成 Service 骨架
	servicePath := filepath.Join(rootDir, "backend", "internal", "service", fmt.Sprintf("%s_service.go", opt.ModuleLower))
	serviceContent := fmt.Sprintf(`package service

import (
	"context"
	"iot_hub/internal/database"
	"iot_hub/internal/model"
)

type %sService struct{}

func New%sService() *%sService {
	return &%sService{}
}

func (s *%sService) List(ctx context.Context, deviceID string) ([]model.%s, error) {
	var items []model.%s
	err := database.DB.WithContext(ctx).Where("device_id = ?", deviceID).Order("created_at DESC").Find(&items).Error
	return items, err
}
`, opt.Name, opt.Name, opt.Name, opt.Name, opt.Name, opt.Name, opt.Name)

	if err := os.WriteFile(servicePath, []byte(serviceContent), 0644); err != nil {
		return fmt.Errorf("failed to create service file: %w", err)
	}

	// 3. 生成 Handler 骨架
	handlerPath := filepath.Join(rootDir, "backend", "internal", "handler", fmt.Sprintf("%s_handler.go", opt.ModuleLower))
	handlerContent := fmt.Sprintf(`package handler

import (
	"net/http"
	"iot_hub/internal/service"

	"github.com/gin-gonic/gin"
)

type %sHandler struct {
	srv *service.%sService
}

func New%sHandler(srv *service.%sService) *%sHandler {
	return &%sHandler{srv: srv}
}

func (h *%sHandler) List(c *gin.Context) {
	deviceID := c.Query("device_id")
	items, err := h.srv.List(c.Request.Context(), deviceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}
`, opt.Name, opt.Name, opt.Name, opt.Name, opt.Name, opt.Name, opt.Name)

	if err := os.WriteFile(handlerPath, []byte(handlerContent), 0644); err != nil {
		return fmt.Errorf("failed to create handler file: %w", err)
	}

	return nil
}
