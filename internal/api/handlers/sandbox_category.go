// internal/api/handlers/sandbox_category.go
package handlers

import (
	"encoding/json"
	"net/http"

	"code-executor-service/internal/category"
	"code-executor-service/internal/service"
	"code-executor-service/pkg/response"
)

type SandboxCategoryHandler struct {
	service *service.SandboxCategoryService
}

func NewSandboxCategoryHandler(svc *service.SandboxCategoryService) *SandboxCategoryHandler {
	return &SandboxCategoryHandler{
		service: svc,
	}
}

// ExecutePipelineSandbox 在沙箱中执行管道
func (h *SandboxCategoryHandler) ExecutePipelineSandbox(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PipelineID string                 `json:"pipeline_id"`
		Inputs     map[string]interface{} `json:"inputs"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "无效的请求体: "+err.Error())
		return
	}

	if req.PipelineID == "" {
		response.BadRequest(w, "管道ID不能为空")
		return
	}

	result, err := h.service.ExecutePipelineInSandbox(r.Context(), req.PipelineID, req.Inputs)
	if err != nil {
		response.BadRequest(w, "沙箱管道执行失败: "+err.Error())
		return
	}

	response.Success(w, result)
}

// ExecutePipelineNormal 正常执行管道
func (h *SandboxCategoryHandler) ExecutePipelineNormal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PipelineID string                 `json:"pipeline_id"`
		Inputs     map[string]interface{} `json:"inputs"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "无效的请求体: "+err.Error())
		return
	}

	if req.PipelineID == "" {
		response.BadRequest(w, "管道ID不能为空")
		return
	}

	result, err := h.service.ExecutePipelineNormal(r.Context(), req.PipelineID, req.Inputs)
	if err != nil {
		response.BadRequest(w, "管道执行失败: "+err.Error())
		return
	}

	response.Success(w, result)
}

// RegisterSandboxMorphism 注册沙箱态射
func (h *SandboxCategoryHandler) RegisterSandboxMorphism(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Code        string `json:"code"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "无效的请求体: "+err.Error())
		return
	}

	if req.ID == "" || req.Name == "" || req.Code == "" {
		response.BadRequest(w, "ID、名称和代码不能为空")
		return
	}

	if err := h.service.RegisterSandboxMorphism(req.ID, req.Name, req.Code, req.Description); err != nil {
		response.BadRequest(w, "注册沙箱态射失败: "+err.Error())
		return
	}

	response.Success(w, map[string]interface{}{
		"message": "沙箱态射注册成功",
		"morphism": map[string]string{
			"id":          req.ID,
			"name":        req.Name,
			"description": req.Description,
		},
	})
}

// CreateDynamicSandboxMorphism 动态创建沙箱态射
func (h *SandboxCategoryHandler) CreateDynamicSandboxMorphism(w http.ResponseWriter, r *http.Request) {
	var req category.DynamicMorphismRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "无效的请求体: "+err.Error())
		return
	}

	if req.ID == "" || req.Name == "" || req.Code == "" {
		response.BadRequest(w, "ID、名称和代码不能为空")
		return
	}

	morphism, err := h.service.CreateDynamicSandboxMorphism(&req)
	if err != nil {
		response.BadRequest(w, "创建动态沙箱态射失败: "+err.Error())
		return
	}

	response.Success(w, map[string]interface{}{
		"message":  "动态沙箱态射创建成功",
		"morphism": morphism,
	})
}
