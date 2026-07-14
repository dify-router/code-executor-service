// internal/mcp/types.go
package mcp

// ExecuteCodeIn execute_code 工具的输入参数
type ExecuteCodeIn struct {
	Code         string         `json:"code" jsonschema:"要执行的 Python 代码，需要定义 main 函数"`
	Inputs       map[string]any `json:"inputs,omitempty" jsonschema:"传给 main 函数的参数"`
	Timeout      int            `json:"timeout,omitempty" jsonschema:"超时时间（秒），默认 10，最大 60"`
	FunctionCall bool           `json:"function_call,omitempty" jsonschema:"true 表示以 function_call 方式执行，即调用 main(**inputs)"`
}

// ListTemplatesIn list_templates 工具不需要参数
type ListTemplatesIn struct{}

// GetSchemaIn get_schema 工具的输入参数
type GetSchemaIn struct {
	Template string `json:"template" jsonschema:"模板名称，如 math_calculator，可先调用 list_templates 获取"`
}

// GetSchemaOut get_schema 工具的返回结果
type GetSchemaOut struct {
	Template string         `json:"template"`
	Schema   map[string]any `json:"schema"`
}

// ExecuteTemplateIn execute_template 工具的输入参数
type ExecuteTemplateIn struct {
	Template string         `json:"template" jsonschema:"模板名称"`
	Inputs   map[string]any `json:"inputs,omitempty" jsonschema:"传给模板的参数，结构可通过 get_schema 查询"`
}

// ListMorphismsIn list_morphisms 工具不需要参数
type ListMorphismsIn struct{}

// ExecutePipelineIn execute_pipeline 工具的输入参数
type ExecutePipelineIn struct {
	PipelineID string         `json:"pipeline_id" jsonschema:"管道 ID，需先通过 REST /api/v1/category/pipelines 创建"`
	Inputs     map[string]any `json:"inputs,omitempty" jsonschema:"管道的输入参数"`
}
