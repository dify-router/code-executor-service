// internal/api/handlers/category.go
package handlers

import (
	"encoding/json"
	"net/http"

	"code-executor-service/internal/service"
	"code-executor-service/pkg/response"
)

type CategoryHandler struct {
	service *service.CategoryExecutorService
}

func NewCategoryHandler(svc *service.CategoryExecutorService) *CategoryHandler {
	return &CategoryHandler{
		service: svc,
	}
}

// CreatePipeline 创建范畴论管道
func (h *CategoryHandler) CreatePipeline(w http.ResponseWriter, r *http.Request) {
	var req service.PipelineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "无效的请求体: "+err.Error())
		return
	}

	if req.Name == "" {
		response.BadRequest(w, "管道名称不能为空")
		return
	}

	if len(req.MorphismIDs) == 0 {
		response.BadRequest(w, "至少需要一个态射")
		return
	}

	pipeline, err := h.service.CreatePipeline(&req)
	if err != nil {
		response.BadRequest(w, "创建管道失败: "+err.Error())
		return
	}

	response.Success(w, map[string]interface{}{
		"message":  "管道创建成功",
		"pipeline": pipeline,
	})
}

// ExecutePipeline 执行范畴论管道
func (h *CategoryHandler) ExecutePipeline(w http.ResponseWriter, r *http.Request) {
	var req service.PipelineExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "无效的请求体: "+err.Error())
		return
	}

	if req.PipelineID == "" {
		response.BadRequest(w, "管道ID不能为空")
		return
	}

	result, err := h.service.ExecutePipeline(r.Context(), &req)
	if err != nil {
		response.BadRequest(w, "执行管道失败: "+err.Error())
		return
	}

	response.Success(w, result)
}

// ListPipelines 列出所有范畴论管道
func (h *CategoryHandler) ListPipelines(w http.ResponseWriter, r *http.Request) {
	pipelines := h.service.GetPipelines()
	response.Success(w, pipelines)
}

// ListMorphisms 列出所有态射
func (h *CategoryHandler) ListMorphisms(w http.ResponseWriter, r *http.Request) {
	morphisms := h.service.GetMorphisms()
	response.Success(w, morphisms)
}

// ComposePipelines 组合管道
func (h *CategoryHandler) ComposePipelines(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Pipeline1 string `json:"pipeline1"`
		Pipeline2 string `json:"pipeline2"`
		Name      string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "无效的请求体: "+err.Error())
		return
	}

	response.Success(w, map[string]interface{}{
		"message": "管道组合功能开发中",
		"request": req,
	})
}
