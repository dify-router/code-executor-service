// internal/category/sandbox_system.go
package category

import (
	"context"
	"fmt"
	"strings"
	"time"

	"code-executor-service/internal/executor"
)

// SandboxCategorySystem 支持沙箱的范畴系统
type SandboxCategorySystem struct {
	*CategorySystem
	executor *executor.CodeExecutor
}

func NewSandboxCategorySystem(executor *executor.CodeExecutor) *SandboxCategorySystem {
	system := &SandboxCategorySystem{
		CategorySystem: NewCategorySystem(),
		executor:       executor,
	}
	
	// 注册预定义沙箱态射
	system.RegisterSandboxMorphismTemplates()
	
	return system
}

// RegisterSandboxMorphism 注册沙箱态射
func (scs *SandboxCategorySystem) RegisterSandboxMorphism(id, name, code, description string) error {
	config := SandboxMorphismConfig{
		ID:          id,
		Name:        name,
		Code:        code,
		SourceType:  "any",
		TargetType:  "sandbox_result",
		Description: description,
		Timeout:     30 * time.Second,
		Executor:    scs.executor,
	}

	morphism := CreateSandboxMorphism(config)
	return scs.RegisterMorphism(morphism)
}

// ExecutePipelineInSandbox 在沙箱中执行整个管道
func (scs *SandboxCategorySystem) ExecutePipelineInSandbox(ctx context.Context, pipelineID string, input Object) PipelineResult {
	// 获取管道
	pipeline, exists := scs.GetPipeline(pipelineID)
	if !exists {
		return PipelineResult{
			Success: false,
			Error:   "管道不存在: " + pipelineID,
		}
	}

	// 将整个管道转换为单个沙箱执行
	sandboxCode := scs.convertPipelineToCode(pipeline)
	return scs.executeSingleSandbox(ctx, sandboxCode, input)
}

// convertPipelineToCode 将管道转换为Python代码
func (scs *SandboxCategorySystem) convertPipelineToCode(pipeline ExecutionPipeline) string {
	code := "def main(input_data):\n"
	code += "    # 自动生成的管道代码 - " + pipeline.Name + "\n"
	code += "    # 管道描述: " + pipeline.Description + "\n"
	code += "    result = input_data\n"
	
	for i, morphism := range pipeline.Composition.Morphisms {
		if isBuiltinMorphism(morphism.ID) {
			code += scs.convertBuiltinMorphismToPython(morphism, i)
		} else if strings.HasPrefix(morphism.ID, "sandbox_") {
			// 沙箱态射 - 使用其代码
			code += fmt.Sprintf("    # 步骤%d: %s - 沙箱态射\n", i+1, morphism.Name)
			code += fmt.Sprintf("    # 注意: 沙箱态射需要在沙箱环境中单独执行\n")
		} else {
			// 对于自定义态射，使用占位符
			code += fmt.Sprintf("    # 步骤%d: %s - 自定义态射\n", i+1, morphism.Name)
		}
	}
	
	code += "    return result\n"
	return code
}

// convertBuiltinMorphismToPython 将内置态射转换为Python代码
func (scs *SandboxCategorySystem) convertBuiltinMorphismToPython(morphism Morphism, step int) string {
	switch morphism.ID {
	case "math_sum":
		return fmt.Sprintf(`
    # 步骤%d: 计算总和 - %s
    if 'numbers' in result:
        result['sum'] = sum(result['numbers'])
    elif isinstance(result, list):
        result = {'sum': sum(result), 'original_data': result}
`, step+1, morphism.Description)
		
	case "math_average":
		return fmt.Sprintf(`
    # 步骤%d: 计算平均值 - %s
    if 'numbers' in result and result['numbers']:
        numbers = result['numbers']
        result['average'] = sum(numbers) / len(numbers)
    elif isinstance(result, list) and result:
        result = {'average': sum(result) / len(result), 'original_data': result}
`, step+1, morphism.Description)
		
	case "math_max":
		return fmt.Sprintf(`
    # 步骤%d: 计算最大值 - %s
    if 'numbers' in result and result['numbers']:
        result['max'] = max(result['numbers'])
    elif isinstance(result, list) and result:
        result = {'max': max(result), 'original_data': result}
`, step+1, morphism.Description)
		
	case "string_uppercase":
		return fmt.Sprintf(`
    # 步骤%d: 转换为大写 - %s
    if 'input' in result:
        result['result'] = result['input'].upper()
    elif 'text' in result:
        result['result'] = result['text'].upper()
    elif isinstance(result, str):
        result = {'result': result.upper(), 'original_data': result}
`, step+1, morphism.Description)
		
	case "string_lowercase":
		return fmt.Sprintf(`
    # 步骤%d: 转换为小写 - %s
    if 'input' in result:
        result['result'] = result['input'].lower()
    elif 'text' in result:
        result['result'] = result['text'].lower()
    elif isinstance(result, str):
        result = {'result': result.lower(), 'original_data': result}
`, step+1, morphism.Description)
		
	case "data_json_parse":
		return fmt.Sprintf(`
    # 步骤%d: 解析JSON字符串 - %s
    import json
    if 'input' in result and isinstance(result['input'], str):
        try:
            parsed = json.loads(result['input'])
            result['parsed'] = parsed
            # 如果解析后是字典，合并到结果中
            if isinstance(parsed, dict):
                for key, value in parsed.items():
                    result[key] = value
        except Exception as e:
            result['parse_error'] = str(e)
`, step+1, morphism.Description)
		
	case "data_json_stringify":
		return fmt.Sprintf(`
    # 步骤%d: 序列化为JSON - %s
    import json
    if 'data' in result:
        result['json_string'] = json.dumps(result['data'])
    else:
        # 序列化整个结果
        result['json_string'] = json.dumps(result)
`, step+1, morphism.Description)
		
	default:
		return fmt.Sprintf("    # 步骤%d: %s - 未实现的态射\n", step+1, morphism.Name)
	}
}

// executeSingleSandbox 执行单个沙箱调用
func (scs *SandboxCategorySystem) executeSingleSandbox(ctx context.Context, code string, input Object) PipelineResult {
	startTime := time.Now()
	
	// 设置超时上下文
	timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 在沙箱中执行代码
	result, err := scs.executor.ExecuteFunction(timeoutCtx, code, input.Data, 30)
	if err != nil {
		return PipelineResult{
			Success:  false,
			Error:    fmt.Sprintf("沙箱执行失败: %s", err.Error()),
			Duration: time.Since(startTime),
		}
	}

	// 构建输出对象
	output := Object{
		ID:   input.ID + "_sandbox_result",
		Type: "sandbox_pipeline_result",
		Data: result,
	}

	// 构建执行步骤（模拟单个步骤）
	step := ExecutionStep{
		MorphismID: "sandbox_pipeline",
		Input:      input,
		Output:     output,
		Duration:   time.Since(startTime),
	}

	return PipelineResult{
		Success:  true,
		Output:   output,
		Steps:    []ExecutionStep{step},
		Duration: time.Since(startTime),
	}
}

// isBuiltinMorphism 检查是否为内置态射
func isBuiltinMorphism(id string) bool {
	builtins := map[string]bool{
		"math_sum":           true,
		"math_average":       true,
		"math_max":           true,
		"math_min":           true,
		"string_uppercase":   true,
		"string_lowercase":   true,
		"data_json_parse":    true,
		"data_json_stringify": true,
		"math_advanced_stats": true,
		"data_csv_parser":    true,
		"text_analyzer":      true,
	}
	return builtins[id]
}
