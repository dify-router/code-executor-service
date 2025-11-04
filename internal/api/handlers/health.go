// internal/api/handlers/health.go
package handlers

import (
	"net/http"
	"time"

	"code-executor-service/internal/service"
	"code-executor-service/pkg/response"
)

type HealthHandler struct {
	service service.Service // 使用接口
}

func NewHealthHandler(svc service.Service) *HealthHandler {
	return &HealthHandler{
		service: svc,
	}
}

// HealthCheck 健康检查
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response.Success(w, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
		"features":  []string{"code_execution", "dynamic_routes", "category_pipelines", "sandbox_execution"},
	})
}

// ReadyCheck 就绪检查
func (h *HealthHandler) ReadyCheck(w http.ResponseWriter, r *http.Request) {
	// 测试沙箱连接
	if h.service.TestConnection(r.Context()) {
		response.Success(w, map[string]interface{}{
			"status": "ready",
			"services": map[string]bool{
				"executor":        true,
				"category_system": true,
				"sandbox_system":  true,
			},
		})
	} else {
		response.Error(w, http.StatusServiceUnavailable, "服务未就绪")
	}
}
