package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"code-executor-service/internal/category"
	"code-executor-service/internal/config"
	"code-executor-service/internal/executor"
	"code-executor-service/internal/models"
)

// Service 统一的执行器服务接口
type Service interface {
	// 代码执行相关
	ExecuteCode(ctx context.Context, req *ExecuteRequest) (*ExecuteResponse, error)
	ExecuteTemplate(ctx context.Context, templateName string, inputs map[string]interface{}) (*ExecuteResponse, error)
	TestConnection(ctx context.Context) bool
	GetTemplates() map[string]interface{}

	// 路由管理相关
	RegisterRoute(route *models.Route) error
	ListRoutes() map[string]*models.Route
	DeleteRoute(method, path string) bool
	ExecuteRoute(ctx context.Context, method, path string, inputs map[string]interface{}) (*ExecuteResponse, error)

	// 范畴论管道相关
	CreatePipeline(name, description string, morphismIDs []string) (string, error)
	ListPipelines() map[string]category.ExecutionPipeline
	ListMorphisms() map[string]category.Morphism
	ComposePipelines(pipelineIDs []string) (string, error)
	GetPipeline(pipelineID string) (category.ExecutionPipeline, bool)
	ExecutePipeline(ctx context.Context, pipelineID string, input category.Object) category.PipelineResult

	// 沙箱范畴相关
	ExecutePipelineInSandbox(ctx context.Context, pipelineID string, inputs map[string]interface{}) (*PipelineExecuteResponse, error)
	ExecutePipelineNormal(ctx context.Context, pipelineID string, inputs map[string]interface{}) (*PipelineExecuteResponse, error)
	RegisterSandboxMorphism(id, name, code, description string) error
	CreateDynamicSandboxMorphism(req *category.DynamicMorphismRequest) (*category.Morphism, error)
}

type ExecutorService struct {
	config   *config.Config
	executor *executor.CodeExecutor
	routes   map[string]*models.Route // 添加路由存储
	mu       sync.RWMutex             // 添加读写锁
}

func NewExecutorService(cfg *config.Config) (*ExecutorService, error) {
	executorConfig := &models.ExecutorConfig{
		Endpoint:       cfg.Sandbox.Endpoint,
		APIKey:         cfg.Sandbox.APIKey,
		ConnectTimeout: cfg.Sandbox.ConnectTimeout,
		ReadTimeout:    cfg.Sandbox.ReadTimeout,
		WriteTimeout:   cfg.Sandbox.WriteTimeout,
		EnableNetwork:  cfg.Sandbox.EnableNetwork,
		MaxRetries:     cfg.Sandbox.MaxRetries,
	}

	codeExecutor := executor.NewCodeExecutor(executorConfig)

	return &ExecutorService{
		config:   cfg,
		executor: codeExecutor,
		routes:   make(map[string]*models.Route), // 初始化路由存储
	}, nil
}

// ExecuteCode 执行代码
func (s *ExecutorService) ExecuteCode(ctx context.Context, req *ExecuteRequest) (*ExecuteResponse, error) {
	if req.FunctionCall {
		result, err := s.executor.ExecuteFunction(ctx, req.Code, req.Inputs, req.Timeout)
		if err != nil {
			return nil, err
		}
		return &ExecuteResponse{
			Success: true,
			Result:  result,
			Type:    "function",
		}, nil
	} else {
		output, err := s.executor.ExecuteSimpleCode(ctx, req.Code, req.Timeout)
		if err != nil {
			return nil, err
		}
		return &ExecuteResponse{
			Success: true,
			Output:  output,
			Type:    "simple",
		}, nil
	}
}

// TestConnection 测试连接
func (s *ExecutorService) TestConnection(ctx context.Context) bool {
	return s.executor.TestConnection(ctx)
}

// GetTemplates 获取代码模板
func (s *ExecutorService) GetTemplates() map[string]interface{} {
	templates := &models.CodeTemplates{}
	return map[string]interface{}{
		"math_calculator": map[string]interface{}{
			"code":        templates.MathCalculator(),
			"description": "数学计算器 - 支持求和、平均值、最大值、最小值、乘积计算",
			"inputs": map[string]interface{}{
				"numbers":    []interface{}{1, 2, 3, 4, 5},
				"operations": []interface{}{"sum", "average", "max", "min", "product"},
			},
		},
		"data_analyzer": map[string]interface{}{
			"code":        templates.DataAnalyzer(),
			"description": "数据分析器 - 支持基础统计和高级统计分析",
			"inputs": map[string]interface{}{
				"dataset": map[string]interface{}{
					"data":          []interface{}{10, 20, 30, 40, 50},
					"analysis_type": "statistical",
				},
			},
		},
		"order_analyzer": map[string]interface{}{
			"code":        templates.OrderAnalyzer(),
			"description": "订单分析器 - 支持订单过滤和统计分析",
			"inputs": map[string]interface{}{
				"orders": []interface{}{
					map[string]interface{}{"id": 1, "date": "2024-01-15", "amount": 150.00, "customer": "Alice"},
					map[string]interface{}{"id": 2, "date": "2024-01-16", "amount": 75.50, "customer": "Bob"},
				},
				"date_filter": "2024-01-16",
				"min_amount":  100.00,
			},
		},
	}
}

// 路由管理方法
func (s *ExecutorService) RegisterRoute(route *models.Route) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := route.Method + ":" + route.Path
	if _, exists := s.routes[key]; exists {
		return fmt.Errorf("路由已存在: %s %s", route.Method, route.Path)
	}

	route.CreatedAt = time.Now().Unix()
	s.routes[key] = route

	return nil
}

func (s *ExecutorService) ListRoutes() map[string]*models.Route {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string]*models.Route)
	for k, v := range s.routes {
		result[k] = v
	}

	return result
}

func (s *ExecutorService) DeleteRoute(method, path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := method + ":" + path
	if _, exists := s.routes[key]; exists {
		delete(s.routes, key)
		return true
	}

	return false
}

// 执行路由代码
func (s *ExecutorService) ExecuteRoute(ctx context.Context, method, path string, inputs map[string]interface{}) (*ExecuteResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 首先尝试精确匹配
	key := method + ":" + path
	route, exists := s.routes[key]

	if !exists {
		// 如果精确匹配失败，尝试匹配带路径参数的路由
		route, exists = s.findRouteWithParams(method, path)
	}

	if !exists {
		return nil, fmt.Errorf("路由不存在: %s %s", method, path)
	}

	req := &ExecuteRequest{
		Code:         route.Code,
		Inputs:       inputs,
		Timeout:      route.Timeout,
		FunctionCall: route.FunctionCall,
	}

	if req.Timeout == 0 {
		req.Timeout = 10
	}

	return s.ExecuteCode(ctx, req)
}

// 查找带路径参数的路由
func (s *ExecutorService) findRouteWithParams(method, actualPath string) (*models.Route, bool) {
	for storedKey, storedRoute := range s.routes {
		// 检查方法是否匹配
		if !strings.HasPrefix(storedKey, method+":") {
			continue
		}

		storedPath := strings.TrimPrefix(storedKey, method+":")

		// 如果存储的路径包含参数，尝试匹配
		if strings.Contains(storedPath, "{") {
			if s.matchPathWithParams(storedPath, actualPath) {
				return storedRoute, true
			}
		}
	}

	return nil, false
}

// 匹配带路径参数的路径
func (s *ExecutorService) matchPathWithParams(storedPath, actualPath string) bool {
	storedParts := strings.Split(storedPath, "/")
	actualParts := strings.Split(actualPath, "/")

	if len(storedParts) != len(actualParts) {
		return false
	}

	for i := 0; i < len(storedParts); i++ {
		storedPart := storedParts[i]
		actualPart := actualParts[i]

		// 如果是路径参数（用花括号表示），跳过匹配
		if strings.HasPrefix(storedPart, "{") && strings.HasSuffix(storedPart, "}") {
			continue
		}
		// 如果是普通路径段，必须精确匹配
		if storedPart != actualPart {
			return false
		}
	}

	return true
}

// ExecuteRequest 执行请求
type ExecuteRequest struct {
	Code         string                 `json:"code"`
	Inputs       map[string]interface{} `json:"inputs,omitempty"`
	Timeout      int                    `json:"timeout,omitempty"`
	FunctionCall bool                   `json:"function_call,omitempty"`
}

// ExecuteResponse 执行响应
type ExecuteResponse struct {
	Success       bool                   `json:"success"`
	Result        map[string]interface{} `json:"result,omitempty"`
	Output        string                 `json:"output,omitempty"`
	Type          string                 `json:"type"`
	ExecutionTime int64                  `json:"execution_time,omitempty"`
}

// ========== 范畴论管道相关方法 (新增) ==========

func (s *ExecutorService) CreatePipeline(name, description string, morphismIDs []string) (string, error) {
	// 简化实现 - 返回一个模拟的管道ID
	return fmt.Sprintf("pipeline_%s_%d", name, time.Now().UnixNano()), nil
}

func (s *ExecutorService) ListPipelines() map[string]category.ExecutionPipeline {
	// 简化实现 - 返回空映射
	return make(map[string]category.ExecutionPipeline)
}

func (s *ExecutorService) ListMorphisms() map[string]category.Morphism {
	// 简化实现 - 返回空映射
	return make(map[string]category.Morphism)
}

func (s *ExecutorService) ComposePipelines(pipelineIDs []string) (string, error) {
	// 简化实现
	if len(pipelineIDs) < 2 {
		return "", fmt.Errorf("至少需要两个管道进行组合")
	}
	return fmt.Sprintf("composed_%s", pipelineIDs[0]), nil
}

func (s *ExecutorService) GetPipeline(pipelineID string) (category.ExecutionPipeline, bool) {
	// 简化实现
	return category.ExecutionPipeline{}, false
}

func (s *ExecutorService) ExecutePipeline(ctx context.Context, pipelineID string, input category.Object) category.PipelineResult {
	// 简化实现
	return category.PipelineResult{
		Success: false,
		Error:   "管道执行未实现",
	}
}

// ========== 沙箱范畴相关方法 (新增) ==========

func (s *ExecutorService) ExecutePipelineInSandbox(ctx context.Context, pipelineID string, inputs map[string]interface{}) (*PipelineExecuteResponse, error) {
	return nil, fmt.Errorf("沙箱管道执行未实现")
}

func (s *ExecutorService) ExecutePipelineNormal(ctx context.Context, pipelineID string, inputs map[string]interface{}) (*PipelineExecuteResponse, error) {
	return nil, fmt.Errorf("普通管道执行未实现")
}

func (s *ExecutorService) RegisterSandboxMorphism(id, name, code, description string) error {
	return fmt.Errorf("沙箱态射注册未实现")
}

func (s *ExecutorService) CreateDynamicSandboxMorphism(req *category.DynamicMorphismRequest) (*category.Morphism, error) {
	return nil, fmt.Errorf("动态沙箱态射创建未实现")
}
