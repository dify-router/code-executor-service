package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"code-executor-service/internal/service"
	"code-executor-service/pkg/response"
)

type ExecuteHandler struct {
	service *service.ExecutorService
}

func NewExecuteHandler(svc *service.ExecutorService) *ExecuteHandler {
	return &ExecuteHandler{
		service: svc,
	}
}

// ExecuteCode 执行代码
// @Summary 执行代码
// @Description 在沙箱中执行 Python 代码
// @Tags execute
// @Accept json
// @Produce json
// @Param request body service.ExecuteRequest true "执行请求"
// @Success 200 {object} service.ExecuteResponse
// @Router /execute [post]
func (h *ExecuteHandler) ExecuteCode(w http.ResponseWriter, r *http.Request) {
	var req service.ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "无效的请求体: "+err.Error())
		return
	}

	// 验证请求
	if req.Code == "" {
		response.BadRequest(w, "代码不能为空")
		return
	}

	if req.Timeout == 0 {
		req.Timeout = 10 // 默认超时 10 秒
	}

	if req.Timeout > 60 {
		response.BadRequest(w, "超时时间不能超过 60 秒")
		return
	}

	// 执行代码
	startTime := time.Now()
	result, err := h.service.ExecuteCode(r.Context(), &req)
	if err != nil {
		response.InternalError(w, "执行失败: "+err.Error())
		return
	}

	// 计算执行时间
	result.ExecutionTime = time.Since(startTime).Milliseconds()

	response.Success(w, result)
}

// ExecuteTemplate 执行模板代码
// @Summary 执行模板代码
// @Description 使用预定义模板执行代码
// @Tags execute
// @Accept json
// @Produce json
// @Param template path string true "模板名称"
// @Param request body map[string]interface{} true "输入参数"
// @Success 200 {object} service.ExecuteResponse
// @Router /execute/template/{template} [post]
func (h *ExecuteHandler) ExecuteTemplate(w http.ResponseWriter, r *http.Request) {
	templateName := r.PathValue("template")
	if templateName == "" {
		response.BadRequest(w, "模板名称不能为空")
		return
	}

	// 解析输入参数
	var inputs map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&inputs); err != nil {
		response.BadRequest(w, "无效的输入参数: "+err.Error())
		return
	}

	// 获取模板
	templates := h.service.GetTemplates()
	template, exists := templates[templateName]
	if !exists {
		response.BadRequest(w, "模板不存在: "+templateName)
		return
	}

	templateMap := template.(map[string]interface{})
	code := templateMap["code"].(string)

	// 执行代码
	req := &service.ExecuteRequest{
		Code:         code,
		Inputs:       inputs,
		Timeout:      10,
		FunctionCall: true,
	}

	startTime := time.Now()
	result, err := h.service.ExecuteCode(r.Context(), req)
	if err != nil {
		response.InternalError(w, "执行失败: "+err.Error())
		return
	}

	result.ExecutionTime = time.Since(startTime).Milliseconds()
	response.Success(w, result)
}
