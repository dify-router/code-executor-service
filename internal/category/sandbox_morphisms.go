// internal/category/sandbox_morphisms.go
package category

import (
	"context"
	"time"

	"code-executor-service/internal/executor"
)

// SandboxMorphismConfig 沙箱态射配置
type SandboxMorphismConfig struct {
	ID          string
	Name        string
	Code        string
	SourceType  string
	TargetType  string
	Description string
	Timeout     time.Duration
	Executor    *executor.CodeExecutor
}

// CreateSandboxMorphism 创建沙箱态射
func CreateSandboxMorphism(config SandboxMorphismConfig) Morphism {
	return Morphism{
		ID:          config.ID,
		Name:        config.Name,
		SourceType:  config.SourceType,
		TargetType:  config.TargetType,
		Description: config.Description,
		Timeout:     config.Timeout,
		Process: func(obj Object) Object {
			return executeSandboxTemplate(obj, config.Code, config.Executor)
		},
	}
}

// executeSandboxTemplate 执行沙箱模板
func executeSandboxTemplate(obj Object, code string, executor *executor.CodeExecutor) Object {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 准备输入参数
	inputs := make(map[string]interface{})
	for k, v := range obj.Data {
		inputs[k] = v
	}

	// 在沙箱中执行模板代码
	result, err := executor.ExecuteFunction(ctx, code, inputs, 30)
	if err != nil {
		return Object{
			ID:   obj.ID + "_sandbox_error",
			Type: "sandbox_error",
			Data: map[string]interface{}{
				"error":       err.Error(),
				"success":     false,
				"input_data":  obj.Data,
				"morphism_id": obj.ID,
			},
		}
	}

	// 返回沙箱执行结果
	return Object{
		ID:   obj.ID + "_sandbox_result",
		Type: "sandbox_result",
		Data: map[string]interface{}{
			"result":      result,
			"success":     true,
			"execution":   "sandbox",
			"morphism_id": obj.ID,
		},
	}
}
