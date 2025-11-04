// internal/service/sandbox_category_service.go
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

// SandboxCategoryService 沙箱范畴服务
type SandboxCategoryService struct {
	categorySys    *category.CategorySystem
	sandboxSys     *category.SandboxCategorySystem
	executor       *executor.CodeExecutor
	dynamicManager *category.DynamicSandboxMorphism
	routes         map[string]*models.Route // 🆕 添加路由存储
	mu             sync.RWMutex             // 🆕 添加锁保证并发安全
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
		routes:         make(map[string]*models.Route), // 🆕 初始化路由存储
	}, nil
}

// ========== 代码执行相关方法 ==========

func (scs *SandboxCategoryService) ExecuteCode(ctx context.Context, req *ExecuteRequest) (*ExecuteResponse, error) {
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

func (scs *SandboxCategoryService) ExecuteTemplate(ctx context.Context, templateName string, inputs map[string]interface{}) (*ExecuteResponse, error) {
	templates := scs.GetTemplates()
	template, exists := templates[templateName]
	if !exists {
		return nil, fmt.Errorf("模板不存在: %s", templateName)
	}

	templateMap := template.(map[string]interface{})
	code := templateMap["code"].(string)

	return scs.ExecuteCode(ctx, &ExecuteRequest{
		Code:         code,
		Inputs:       inputs,
		FunctionCall: true,
		Timeout:      30,
	})
}

func (scs *SandboxCategoryService) TestConnection(ctx context.Context) bool {
	return scs.executor.TestConnection(ctx)
}

func (scs *SandboxCategoryService) GetTemplates() map[string]interface{} {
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

// ========== 路由管理相关方法 ==========

// ========== 修复路由管理方法 ==========

func (scs *SandboxCategoryService) RegisterRoute(route *models.Route) error {
	scs.mu.Lock()
	defer scs.mu.Unlock()

	key := route.Method + ":" + route.Path
	if _, exists := scs.routes[key]; exists {
		return fmt.Errorf("路由已存在: %s %s", route.Method, route.Path)
	}

	scs.routes[key] = route
	return nil
}

func (scs *SandboxCategoryService) ListRoutes() map[string]*models.Route {
	scs.mu.RLock()
	defer scs.mu.RUnlock()

	result := make(map[string]*models.Route)
	for k, v := range scs.routes {
		result[k] = v
	}
	return result
}

func (scs *SandboxCategoryService) DeleteRoute(method, path string) bool {
	scs.mu.Lock()
	defer scs.mu.Unlock()

	key := method + ":" + path
	if _, exists := scs.routes[key]; exists {
		delete(scs.routes, key)
		return true
	}
	return false
}

func (scs *SandboxCategoryService) ExecuteRoute(ctx context.Context, method, path string, inputs map[string]interface{}) (*ExecuteResponse, error) {
	scs.mu.RLock()
	defer scs.mu.RUnlock()

	key := method + ":" + path
	route, exists := scs.routes[key]
	if !exists {
		return nil, fmt.Errorf("路由不存在: %s %s", method, path)
	}

	// 实际执行路由代码
	result, err := scs.executor.ExecuteFunction(ctx, route.Code, inputs, route.Timeout)
	if err != nil {
		return nil, fmt.Errorf("路由执行失败: %v", err)
	}

	return &ExecuteResponse{
		Success: true,
		Result:  result,
		Type:    "function",
	}, nil
}

// ========== 范畴论管道相关方法 ==========

func (scs *SandboxCategoryService) CreatePipeline(name, description string, morphismIDs []string) (string, error) {
	// 获取态射
	var morphisms []category.Morphism
	for _, morphismID := range morphismIDs {
		morphism, exists := scs.categorySys.GetMorphism(morphismID)
		if !exists {
			// 如果在普通系统中找不到，尝试在沙箱系统中找
			morphism, exists = scs.sandboxSys.GetMorphism(morphismID)
			if !exists {
				return "", fmt.Errorf("态射不存在: %s", morphismID)
			}
		}
		morphisms = append(morphisms, morphism)
	}

	if len(morphisms) == 0 {
		return "", fmt.Errorf("至少需要一个态射")
	}

	// 创建组合 - 使用第一个态射的名称作为组合名称
	compositionName := fmt.Sprintf("composition_%s_%d", name, time.Now().UnixNano())
	composition := scs.categorySys.Compose(compositionName, morphisms...)

	// 创建管道并返回管道ID
	pipeline := scs.categorySys.CreatePipeline(name, description, composition)
	return pipeline.ID, nil
}

func (scs *SandboxCategoryService) ListPipelines() map[string]category.ExecutionPipeline {
	// 转换指针类型为值类型
	pipelinesPtr := scs.categorySys.GetAllPipelines()
	pipelines := make(map[string]category.ExecutionPipeline)
	for id, pipelinePtr := range pipelinesPtr {
		if pipelinePtr != nil {
			pipelines[id] = *pipelinePtr
		}
	}
	return pipelines
}

func (scs *SandboxCategoryService) ListMorphisms() map[string]category.Morphism {
	// 合并普通态射和沙箱态射
	allMorphisms := make(map[string]category.Morphism)

	// 添加普通态射
	for id, morphism := range scs.categorySys.GetAllMorphisms() {
		allMorphisms[id] = morphism
	}

	// 添加沙箱态射
	for id, morphism := range scs.sandboxSys.GetAllMorphisms() {
		allMorphisms[id] = morphism
	}

	return allMorphisms
}

func (scs *SandboxCategoryService) ComposePipelines(pipelineIDs []string) (string, error) {
	// 简化实现 - 在实际项目中应该实现管道组合逻辑
	if len(pipelineIDs) < 2 {
		return "", fmt.Errorf("至少需要两个管道进行组合")
	}

	// 创建一个新的组合管道
	compositionName := fmt.Sprintf("composed_%d", time.Now().UnixNano())

	// 获取所有管道的态射
	var allMorphisms []category.Morphism
	for _, pipelineID := range pipelineIDs {
		pipeline, exists := scs.GetPipeline(pipelineID)
		if !exists {
			return "", fmt.Errorf("管道不存在: %s", pipelineID)
		}
		allMorphisms = append(allMorphisms, pipeline.Composition.Morphisms...)
	}

	// 创建新的组合
	composition := scs.categorySys.Compose(compositionName, allMorphisms...)

	// 创建新管道并返回ID
	pipelineName := fmt.Sprintf("composed_%s", pipelineIDs[0])
	pipeline := scs.categorySys.CreatePipeline(pipelineName, "组合管道", composition)

	return pipeline.ID, nil
}

func (scs *SandboxCategoryService) GetPipeline(pipelineID string) (category.ExecutionPipeline, bool) {
	pipelines := scs.categorySys.GetAllPipelines()
	pipelinePtr, exists := pipelines[pipelineID]
	if !exists || pipelinePtr == nil {
		return category.ExecutionPipeline{}, false
	}
	return *pipelinePtr, true
}

func (scs *SandboxCategoryService) ExecutePipeline(ctx context.Context, pipelineID string, input category.Object) category.PipelineResult {
	// 检查管道是否存在
	if _, exists := scs.categorySys.GetPipeline(pipelineID); !exists {
		return category.PipelineResult{
			Success: false,
			Error:   fmt.Sprintf("管道不存在: %s", pipelineID),
		}
	}

	// 执行管道
	return scs.categorySys.ExecutePipeline(ctx, pipelineID, input)
}

// ========== 沙箱范畴相关方法 ==========

func (scs *SandboxCategoryService) ExecutePipelineInSandbox(ctx context.Context, pipelineID string, inputs map[string]interface{}) (*PipelineExecuteResponse, error) {
	inputObj := category.Object{
		ID:   fmt.Sprintf("sandbox_input_%d", time.Now().UnixNano()),
		Type: "pipeline_input",
		Data: inputs,
	}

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

func (scs *SandboxCategoryService) ExecutePipelineNormal(ctx context.Context, pipelineID string, inputs map[string]interface{}) (*PipelineExecuteResponse, error) {
	inputObj := category.Object{
		ID:   fmt.Sprintf("normal_input_%d", time.Now().UnixNano()),
		Type: "pipeline_input",
		Data: inputs,
	}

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

func (scs *SandboxCategoryService) RegisterSandboxMorphism(id, name, code, description string) error {
	return scs.sandboxSys.RegisterSandboxMorphism(id, name, code, description)
}

func (scs *SandboxCategoryService) CreateDynamicSandboxMorphism(req *category.DynamicMorphismRequest) (*category.Morphism, error) {
	return scs.dynamicManager.CreateDynamicMorphism(req)
}

// ========== 兼容性方法 ==========

// ExecutePipelineWithRequest 兼容原有接口的管道执行
func (scs *SandboxCategoryService) ExecutePipelineWithRequest(ctx context.Context, req *PipelineExecuteRequest) (*PipelineExecuteResponse, error) {
	// 根据请求决定使用沙箱还是正常执行
	if req.UseSandbox {
		return scs.ExecutePipelineInSandbox(ctx, req.PipelineID, req.Inputs)
	} else {
		return scs.ExecutePipelineNormal(ctx, req.PipelineID, req.Inputs)
	}
}

// CreatePipelineWithRequest 兼容原有接口的管道创建
func (scs *SandboxCategoryService) CreatePipelineWithRequest(req *PipelineRequest) (string, error) {
	return scs.CreatePipeline(req.Name, req.Description, req.MorphismIDs)
}

// GetPipelines 兼容原有接口
func (scs *SandboxCategoryService) GetPipelines() map[string]*category.ExecutionPipeline {
	return scs.categorySys.GetAllPipelines()
}

// GetMorphisms 兼容原有接口
func (scs *SandboxCategoryService) GetMorphisms() map[string]category.Morphism {
	return scs.ListMorphisms()
}
