// internal/api/handlers/templates.go
package handlers

import (
	"net/http"

	"code-executor-service/internal/service"
	"code-executor-service/pkg/response"
)

type TemplatesHandler struct {
	service *service.CategoryExecutorService
}

func NewTemplatesHandler(svc *service.CategoryExecutorService) *TemplatesHandler {
	return &TemplatesHandler{
		service: svc,
	}
}

// ListTemplates 列出所有模板
func (h *TemplatesHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	templates := h.service.GetTemplates()
	response.Success(w, templates)
}

// GetTemplate 获取模板详情
func (h *TemplatesHandler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	templateName := r.PathValue("name")
	if templateName == "" {
		response.BadRequest(w, "模板名称不能为空")
		return
	}

	templates := h.service.GetTemplates()
	template, exists := templates[templateName]
	if !exists {
		response.BadRequest(w, "模板不存在: "+templateName)
		return
	}

	response.Success(w, template)
}
