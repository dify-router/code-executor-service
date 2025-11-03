// internal/api/handlers/routes.go
package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"
    "strings"

    "code-executor-service/internal/models"
    "code-executor-service/internal/service"
    "code-executor-service/pkg/response"
)

type RoutesHandler struct {
    service *service.ExecutorService
}

func NewRoutesHandler(svc *service.ExecutorService) *RoutesHandler {
    return &RoutesHandler{
        service: svc,
    }
}

// RegisterRoute 注册路由
func (h *RoutesHandler) RegisterRoute(w http.ResponseWriter, r *http.Request) {
    var req models.RouteRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        response.BadRequest(w, "无效的请求体: "+err.Error())
        return
    }

    // 验证请求
    if req.Path == "" {
        response.BadRequest(w, "路径不能为空")
        return
    }
    if req.Method == "" {
        response.BadRequest(w, "方法不能为空")
        return
    }
    if req.Code == "" {
        response.BadRequest(w, "代码不能为空")
        return
    }

    // 标准化方法
    req.Method = strings.ToUpper(req.Method)

    // 创建路由
    route := &models.Route{
        Path:        req.Path,
        Method:      req.Method,
        Code:        req.Code,
        Description: req.Description,
        Timeout:     req.Timeout,
        FunctionCall: true,
    }

    // 注册路由
    if err := h.service.RegisterRoute(route); err != nil {
        response.BadRequest(w, "注册路由失败: "+err.Error())
        return
    }

    response.Success(w, map[string]interface{}{
        "message": "路由注册成功",
        "route":   route,
    })
}

// ListRoutes 列出所有路由
func (h *RoutesHandler) ListRoutes(w http.ResponseWriter, r *http.Request) {
    routes := h.service.ListRoutes()
    response.Success(w, routes)
}

// DeleteRoute 删除路由
func (h *RoutesHandler) DeleteRoute(w http.ResponseWriter, r *http.Request) {
    method := r.PathValue("method")
    path := r.PathValue("path")
    
    if method == "" || path == "" {
        response.BadRequest(w, "方法和路径不能为空")
        return
    }
    
    if h.service.DeleteRoute(method, path) {
        response.Success(w, map[string]string{
            "message": "路由删除成功",
        })
    } else {
        response.BadRequest(w, "路由不存在")
    }
}

// ExecuteRouteAPI 通过API执行已注册的路由
func (h *RoutesHandler) ExecuteRouteAPI(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Method  string                 `json:"method"`
        Path    string                 `json:"path"`
        Inputs  map[string]interface{} `json:"inputs,omitempty"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        response.BadRequest(w, "无效的请求体: "+err.Error())
        return
    }

    // 验证请求
    if req.Method == "" {
        response.BadRequest(w, "方法不能为空")
        return
    }
    if req.Path == "" {
        response.BadRequest(w, "路径不能为空")
        return
    }

    // 执行路由
    result, err := h.service.ExecuteRoute(r.Context(), req.Method, req.Path, req.Inputs)
    if err != nil {
        response.NotFound(w, "路由执行失败: "+err.Error())
        return
    }

    response.Success(w, result)
}

// ExecuteRoute 执行路由 - 修复版本
func (h *RoutesHandler) ExecuteRoute(w http.ResponseWriter, r *http.Request) {
    method := r.Method
    path := r.URL.Path
    
    // 初始化参数map
    inputs := make(map[string]interface{})
    
    // 第一步：对于所有请求方法，都提取查询参数
    query := r.URL.Query()
    for key, values := range query {
        if len(values) == 1 {
            inputs[key] = values[0]
        } else {
            inputs[key] = values
        }
    }
    
    // 第二步：如果是 POST、PUT、PATCH，从 body 读取并合并
    if method == "POST" || method == "PUT" || method == "PATCH" {
        var bodyParams map[string]interface{}
        if err := json.NewDecoder(r.Body).Decode(&bodyParams); err == nil {
            // 合并body参数到inputs（body参数优先级高于查询参数）
            for key, value := range bodyParams {
                inputs[key] = value
            }
        }
    }
    
    // 第三步：提取路径参数（路径参数优先级最高）
    h.extractPathParams(r, inputs)
    
    // 第四步：处理参数类型转换
    h.normalizeParams(inputs)
    
    // 执行路由
    result, err := h.service.ExecuteRoute(r.Context(), method, path, inputs)
    if err != nil {
        response.NotFound(w, "路由不存在或执行失败: "+err.Error())
        return
    }
    
    response.Success(w, result)
}

// 提取路径参数
func (h *RoutesHandler) extractPathParams(r *http.Request, inputs map[string]interface{}) {
    routes := h.service.ListRoutes()
    
    currentPath := r.URL.Path
    currentMethod := r.Method
    
    for key := range routes {
        if !strings.HasPrefix(key, currentMethod+":") {
            continue
        }
        
        storedPath := strings.TrimPrefix(key, currentMethod+":")
        
        if strings.Contains(storedPath, "{") {
            if params := h.matchAndExtractParams(storedPath, currentPath); params != nil {
                for key, value := range params {
                    inputs[key] = value
                }
                break
            }
        }
    }
}

// 匹配路径并提取参数
func (h *RoutesHandler) matchAndExtractParams(storedPath, actualPath string) map[string]string {
    storedParts := strings.Split(storedPath, "/")
    actualParts := strings.Split(actualPath, "/")
    
    if len(storedParts) != len(actualParts) {
        return nil
    }
    
    params := make(map[string]string)
    
    for i := 0; i < len(storedParts); i++ {
        storedPart := storedParts[i]
        actualPart := actualParts[i]
        
        if strings.HasPrefix(storedPart, "{") && strings.HasSuffix(storedPart, "}") {
            paramName := strings.TrimSuffix(strings.TrimPrefix(storedPart, "{"), "}")
            params[paramName] = actualPart
        } else if storedPart != actualPart {
            return nil
        }
    }
    
    return params
}

// 规范化参数类型（新增方法）
func (h *RoutesHandler) normalizeParams(inputs map[string]interface{}) {
    for key, value := range inputs {
        switch v := value.(type) {
        case string:
            // 布尔值转换
            if v == "true" {
                inputs[key] = true
            } else if v == "false" {
                inputs[key] = false
            }
            // 数字转换（可选）
            if intVal, err := strconv.Atoi(v); err == nil {
                inputs[key] = intVal
            } else if floatVal, err := strconv.ParseFloat(v, 64); err == nil {
                inputs[key] = floatVal
            }
        }
    }
}
