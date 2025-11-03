package handlers

import (
	"net/http"

	"code-executor-service/internal/service"
	"code-executor-service/pkg/response"
)

type TemplatesHandler struct {
	service *service.ExecutorService
}

func NewTemplatesHandler(svc *service.ExecutorService) *TemplatesHandler {
	return &TemplatesHandler{
		service: svc,
	}
}

// ListTemplates 列出所有模板
// @Summary 列出模板
// @Description 获取所有可用的代码模板
// @Tags templates
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /templates [get]
func (h *TemplatesHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	templates := h.service.GetTemplates()
	response.Success(w, templates)
}

// GetTemplate 获取模板详情
// @Summary 获取模板
// @Description 获取指定模板的详细信息
// @Tags templates
// @Produce json
// @Param name path string true "模板名称"
// @Success 200 {object} map[string]interface{}
// @Router /templates/{name} [get]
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
