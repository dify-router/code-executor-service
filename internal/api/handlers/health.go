package handlers

import (
    "context"
	"net/http"
	"time"

	"code-executor-service/internal/service"
	"code-executor-service/pkg/response"
)

type HealthHandler struct {
	service *service.ExecutorService
}

func NewHealthHandler(svc *service.ExecutorService) *HealthHandler {
	return &HealthHandler{
		service: svc,
	}
}

// HealthCheck 健康检查
// @Summary 健康检查
// @Description 检查服务状态和沙箱连接
// @Tags health
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /health [get]
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	sandboxConnected := h.service.TestConnection(ctx)

	status := map[string]interface{}{
		"status":            "healthy",
		"timestamp":         time.Now().Unix(),
		"sandbox_connected": sandboxConnected,
		"version":           "1.0.0",
	}

	response.Success(w, status)
}

// ReadyCheck 就绪检查
// @Summary 就绪检查
// @Description 检查服务是否就绪
// @Tags health
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /ready [get]
func (h *HealthHandler) ReadyCheck(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"status":    "ready",
		"timestamp": time.Now().Unix(),
	}
	response.Success(w, status)
}
