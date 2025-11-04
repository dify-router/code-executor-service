// internal/api/handlers/category.go
package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"code-executor-service/internal/category"
	"code-executor-service/internal/service"
	"code-executor-service/pkg/response"
)

type CategoryHandler struct {
	service service.Service // 使用接口
}

func NewCategoryHandler(svc service.Service) *CategoryHandler {
	return &CategoryHandler{
		service: svc,
	}
}

// CreatePipeline 创建管道
func (h *CategoryHandler) CreatePipeline(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		MorphismIDs []string `json:"morphism_ids"`
	}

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

	pipelineID, err := h.service.CreatePipeline(req.Name, req.Description, req.MorphismIDs)
	if err != nil {
		response.BadRequest(w, "创建管道失败: "+err.Error())
		return
	}

	response.Success(w, map[string]interface{}{
		"message":     "管道创建成功",
		"pipeline_id": pipelineID,
	})
}

// ListPipelines 列出管道
func (h *CategoryHandler) ListPipelines(w http.ResponseWriter, r *http.Request) {
	pipelines := h.service.ListPipelines()
	response.Success(w, pipelines)
}

// ListMorphisms 列出态射
func (h *CategoryHandler) ListMorphisms(w http.ResponseWriter, r *http.Request) {
	morphisms := h.service.ListMorphisms()
	response.Success(w, morphisms)
}

// ComposePipelines 组合管道
func (h *CategoryHandler) ComposePipelines(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PipelineIDs []string `json:"pipeline_ids"`
		Name        string   `json:"name"`
		Description string   `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "无效的请求体: "+err.Error())
		return
	}

	if len(req.PipelineIDs) < 2 {
		response.BadRequest(w, "至少需要两个管道进行组合")
		return
	}

	pipelineID, err := h.service.ComposePipelines(req.PipelineIDs)
	if err != nil {
		response.BadRequest(w, "管道组合失败: "+err.Error())
		return
	}

	response.Success(w, map[string]interface{}{
		"message":     "管道组合成功",
		"pipeline_id": pipelineID,
	})
}

// ExecutePipeline 执行管道（默认执行）
func (h *CategoryHandler) ExecutePipeline(w http.ResponseWriter, r *http.Request) {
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

	// 使用默认的管道执行（向后兼容）
	inputObj := category.Object{
		ID:   fmt.Sprintf("input_%d", time.Now().UnixNano()),
		Type: "pipeline_input",
		Data: req.Inputs,
	}

	result := h.service.ExecutePipeline(r.Context(), req.PipelineID, inputObj)

	if !result.Success {
		response.BadRequest(w, "管道执行失败: "+result.Error)
		return
	}

	response.Success(w, map[string]interface{}{
		"success":     true,
		"output":      result.Output.Data,
		"steps":       result.Steps,
		"duration":    result.Duration.String(),
		"pipeline_id": req.PipelineID,
	})
}
