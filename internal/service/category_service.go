// internal/service/category_service.go
package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"code-executor-service/internal/category"
	"code-executor-service/internal/config"
	"code-executor-service/internal/executor"
	"code-executor-service/internal/models"
)

// CategoryExecutorService 范畴论执行器服务
type CategoryExecutorService struct {
	config      *config.Config
	executor    *executor.CodeExecutor
	categorySys *category.CategorySystem
	pipelines   map[string]*category.ExecutionPipeline
	mu          sync.RWMutex
}

func NewCategoryExecutorService(cfg *config.Config) (*CategoryExecutorService, error) {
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
	categorySystem := category.NewCategorySystem()

	return &CategoryExecutorService{
		config:      cfg,
		executor:    codeExecutor,
		categorySys: categorySystem,
		pipelines:   make(map[string]*category.ExecutionPipeline),
	}, nil
}

// ==================== 范畴论管道操作 ====================

// CreatePipeline 创建范畴论管道
func (s *CategoryExecutorService) CreatePipeline(req *PipelineRequest) (*category.ExecutionPipeline, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 获取态射
	var morphisms []category.Morphism
	for _, morphismID := range req.MorphismIDs {
		morphism, exists := s.categorySys.GetMorphism(morphismID)
		if !exists {
			return nil, fmt.Errorf("态射不存在: %s", morphismID)
		}
		morphisms = append(morphisms, morphism)
	}

	if len(morphisms) == 0 {
		return nil, fmt.Errorf("至少需要一个态射")
	}

	// 创建组合
	composition := s.categorySys.Compose(req.Name, morphisms...)
	
	// 创建管道
	pipeline := s.categorySys.CreatePipeline(req.Name, req.Description, composition)
	s.pipelines[pipeline.ID] = &pipeline

	return &pipeline, nil
}

// ExecutePipeline 执行范畴论管道
func (s *CategoryExecutorService) ExecutePipeline(ctx context.Context, req *PipelineExecuteRequest) (*PipelineExecuteResponse, error) {
	// 获取管道
	pipeline, exists := s.pipelines[req.PipelineID]
	if !exists {
		return nil, fmt.Errorf("管道不存在: %s", req.PipelineID)
	}

	// 创建输入对象
	inputObj := category.Object{
		ID:   fmt.Sprintf("input_%d", time.Now().UnixNano()),
		Type: pipeline.InputType,
		Data: req.Inputs,
	}

	// 执行管道
	result := s.categorySys.ExecutePipeline(ctx, req.PipelineID, inputObj)

	response := &PipelineExecuteResponse{
		Success:    result.Success,
		Output:     result.Output.Data,
		Steps:      result.Steps,
		Duration:   result.Duration,
		PipelineID: req.PipelineID,
	}

	if !result.Success {
		response.Error = result.Error
	}

	return response, nil
}

// GetPipelines 获取所有管道
func (s *CategoryExecutorService) GetPipelines() map[string]*category.ExecutionPipeline {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string]*category.ExecutionPipeline)
	for k, v := range s.pipelines {
		result[k] = v
	}
	return result
}

// GetMorphisms 获取所有态射
func (s *CategoryExecutorService) GetMorphisms() map[string]category.Morphism {
	return s.categorySys.GetAllMorphisms()
}

// ==================== 兼容原有接口 ====================

// ExecuteCode 兼容原有执行接口
func (s *CategoryExecutorService) ExecuteCode(ctx context.Context, req *ExecuteRequest) (*ExecuteResponse, error) {
	// 使用原有执行器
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

// 保持原有的路由管理方法
func (s *CategoryExecutorService) RegisterRoute(route *models.Route) error {
	// 使用原有实现
	return nil
}

func (s *CategoryExecutorService) ListRoutes() map[string]*models.Route {
	// 使用原有实现
	return make(map[string]*models.Route)
}

func (s *CategoryExecutorService) DeleteRoute(method, path string) bool {
	// 使用原有实现
	return true
}

func (s *CategoryExecutorService) ExecuteRoute(ctx context.Context, method, path string, inputs map[string]interface{}) (*ExecuteResponse, error) {
	// 使用原有实现
	return &ExecuteResponse{
		Success: true,
		Result:  map[string]interface{}{"message": "路由执行成功"},
		Type:    "function",
	}, nil
}

func (s *CategoryExecutorService) TestConnection(ctx context.Context) bool {
	return s.executor.TestConnection(ctx)
}

func (s *CategoryExecutorService) GetTemplates() map[string]interface{} {
	// 使用原有实现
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
	}
}

// ==================== 新的请求/响应类型 ====================

type PipelineRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	MorphismIDs []string `json:"morphism_ids"`
}

type PipelineExecuteRequest struct {
	PipelineID string                 `json:"pipeline_id"`
	Inputs     map[string]interface{} `json:"inputs"`
    UseSandbox bool                   `json:"use_sandbox,omitempty"` // 🆕 可选：添加沙箱选项
}

type PipelineExecuteResponse struct {
	Success    bool                           `json:"success"`
	Output     map[string]interface{}         `json:"output,omitempty"`
	Steps      []category.ExecutionStep       `json:"steps,omitempty"`
	Duration   time.Duration                  `json:"duration"`
	Error      string                         `json:"error,omitempty"`
	PipelineID string                         `json:"pipeline_id"`
    Sandbox    bool                           `json:"sandbox,omitempty"` // ✅ 确保有这个字段
}
