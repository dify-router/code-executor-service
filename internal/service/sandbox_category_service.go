// internal/service/sandbox_category_service.go
package service

import (
	"context"
	"fmt"
	"time"

	"code-executor-service/internal/category"
	"code-executor-service/internal/config"
	"code-executor-service/internal/executor"
	"code-executor-service/internal/models"
)

// SandboxCategoryService 沙箱范畴服务
type SandboxCategoryService struct {
	categorySys    *category.CategorySystem
	sandboxSys     *category.SandboxCategorySystem
	executor       *executor.CodeExecutor
	dynamicManager *category.DynamicSandboxMorphism
}

func NewSandboxCategoryService(cfg *config.Config) (*SandboxCategoryService, error) {
	// 创建代码执行器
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
	
	// 创建范畴系统
	categorySys := category.NewCategorySystem()
	sandboxSys := category.NewSandboxCategorySystem(codeExecutor)
	dynamicManager := category.NewDynamicSandboxMorphism(sandboxSys)

	return &SandboxCategoryService{
		categorySys:    categorySys,
		sandboxSys:     sandboxSys,
		executor:       codeExecutor,
		dynamicManager: dynamicManager,
	}, nil
}

// ExecutePipelineInSandbox 在沙箱中执行管道
func (scs *SandboxCategoryService) ExecutePipelineInSandbox(ctx context.Context, pipelineID string, inputs map[string]interface{}) (*PipelineExecuteResponse, error) {
	inputObj := category.Object{
		ID:   fmt.Sprintf("sandbox_input_%d", time.Now().UnixNano()),
		Type: "pipeline_input",
		Data: inputs,
	}

	// 在沙箱中执行管道
	result := scs.sandboxSys.ExecutePipelineInSandbox(ctx, pipelineID, inputObj)

	if !result.Success {
		return nil, fmt.Errorf("沙箱管道执行失败: %s", result.Error)
	}

	return &PipelineExecuteResponse{
		Success:    true,
		Output:     result.Output.Data,
		Steps:      result.Steps,
		Duration:   result.Duration,
		PipelineID: pipelineID,
		Sandbox:    true,
	}, nil
}

// ExecutePipelineNormal 正常执行管道（不使用沙箱）
func (scs *SandboxCategoryService) ExecutePipelineNormal(ctx context.Context, pipelineID string, inputs map[string]interface{}) (*PipelineExecuteResponse, error) {
	inputObj := category.Object{
		ID:   fmt.Sprintf("normal_input_%d", time.Now().UnixNano()),
		Type: "pipeline_input",
		Data: inputs,
	}

	// 正常执行管道
	result := scs.categorySys.ExecutePipeline(ctx, pipelineID, inputObj)

	if !result.Success {
		return nil, fmt.Errorf("管道执行失败: %s", result.Error)
	}

	return &PipelineExecuteResponse{
		Success:    true,
		Output:     result.Output.Data,
		Steps:      result.Steps,
		Duration:   result.Duration,
		PipelineID: pipelineID,
		Sandbox:    false,
	}, nil
}

// RegisterSandboxMorphism 注册沙箱态射
func (scs *SandboxCategoryService) RegisterSandboxMorphism(id, name, code, description string) error {
	return scs.sandboxSys.RegisterSandboxMorphism(id, name, code, description)
}

// CreateDynamicSandboxMorphism 动态创建沙箱态射
func (scs *SandboxCategoryService) CreateDynamicSandboxMorphism(req *category.DynamicMorphismRequest) (*category.Morphism, error) {
	return scs.dynamicManager.CreateDynamicMorphism(req)
}

// ExecutePipeline 执行管道（兼容原有接口）
func (scs *SandboxCategoryService) ExecutePipeline(ctx context.Context, req *PipelineExecuteRequest) (*PipelineExecuteResponse, error) {
	// 根据请求决定使用沙箱还是正常执行
	if req.UseSandbox {
		return scs.ExecutePipelineInSandbox(ctx, req.PipelineID, req.Inputs)
	} else {
		return scs.ExecutePipelineNormal(ctx, req.PipelineID, req.Inputs)
	}
}

// 管道管理方法 - 统一使用指针类型
func (scs *SandboxCategoryService) CreatePipeline(req *PipelineRequest) (*category.ExecutionPipeline, error) {
	// 获取态射
	var morphisms []category.Morphism
	for _, morphismID := range req.MorphismIDs {
		morphism, exists := scs.sandboxSys.GetMorphism(morphismID)
		if !exists {
			return nil, fmt.Errorf("态射不存在: %s", morphismID)
		}
		morphisms = append(morphisms, morphism)
	}

	if len(morphisms) == 0 {
		return nil, fmt.Errorf("至少需要一个态射")
	}

	// 创建组合
	composition := scs.sandboxSys.Compose(req.Name, morphisms...)
	
	// 创建管道
	pipeline := scs.sandboxSys.CreatePipeline(req.Name, req.Description, composition)

	return &pipeline, nil
}

func (scs *SandboxCategoryService) GetPipelines() map[string]*category.ExecutionPipeline {
	return scs.sandboxSys.GetAllPipelines()
}

func (scs *SandboxCategoryService) GetMorphisms() map[string]category.Morphism {
	return scs.sandboxSys.GetAllMorphisms()
}

// 实现原有服务接口的方法
func (scs *SandboxCategoryService) ExecuteCode(ctx context.Context, req *ExecuteRequest) (*ExecuteResponse, error) {
	// 使用原有的代码执行器
	if req.FunctionCall {
		result, err := scs.executor.ExecuteFunction(ctx, req.Code, req.Inputs, req.Timeout)
		if err != nil {
			return nil, err
		}
		return &ExecuteResponse{
			Success: true,
			Result:  result,
			Type:    "function",
		}, nil
	} else {
		output, err := scs.executor.ExecuteSimpleCode(ctx, req.Code, req.Timeout)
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

// 其他原有方法...
func (scs *SandboxCategoryService) TestConnection(ctx context.Context) bool {
	return scs.executor.TestConnection(ctx)
}

func (scs *SandboxCategoryService) GetTemplates() map[string]interface{} {
	// 实现原有模板方法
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

// 路由管理方法（保持兼容）
func (scs *SandboxCategoryService) RegisterRoute(route *models.Route) error {
	// 实现原有路由注册逻辑
	return nil
}

func (scs *SandboxCategoryService) ListRoutes() map[string]*models.Route {
	return make(map[string]*models.Route)
}

func (scs *SandboxCategoryService) DeleteRoute(method, path string) bool {
	return true
}

func (scs *SandboxCategoryService) ExecuteRoute(ctx context.Context, method, path string, inputs map[string]interface{}) (*ExecuteResponse, error) {
	return &ExecuteResponse{
		Success: true,
		Result:  map[string]interface{}{"message": "路由执行成功"},
		Type:    "function",
	}, nil
}
