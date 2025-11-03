// internal/api/handlers/routes.go
package handlers

import (
    "encoding/json"
    "net/http"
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
        FunctionCall: true, // 路由通常都是函数调用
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

// ExecuteRoute 执行路由
func (h *RoutesHandler) ExecuteRoute(w http.ResponseWriter, r *http.Request) {
    method := r.Method
    path := r.URL.Path
    
    // 解析路径参数和查询参数
    var inputs map[string]interface{}
    
    // 如果是 POST、PUT、PATCH，从 body 读取
    if method == "POST" || method == "PUT" || method == "PATCH" {
        if err := json.NewDecoder(r.Body).Decode(&inputs); err != nil {
            inputs = make(map[string]interface{})
        }
    } else {
        // 对于 GET、DELETE，从查询参数读取
        inputs = make(map[string]interface{})
        query := r.URL.Query()
        for key, values := range query {
            if len(values) == 1 {
                inputs[key] = values[0]
            } else {
                inputs[key] = values
            }
        }
    }
    
    // 执行路由
    result, err := h.service.ExecuteRoute(r.Context(), method, path, inputs)
    if err != nil {
        response.NotFound(w, "路由不存在或执行失败: "+err.Error())
        return
    }
    
    response.Success(w, result)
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
