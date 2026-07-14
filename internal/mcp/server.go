// internal/mcp/server.go
package mcp

import (
	"context"
	"fmt"

	"code-executor-service/internal/category"
	"code-executor-service/internal/service"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// NewServer 构建一个 MCP server，把现有 service.Service 的能力（代码执行、模板、
// 态射、管道）包装成 MCP 工具，逻辑上和 internal/api/handlers 平级，都只调用
// service 层，不重复业务逻辑。
func NewServer(svc service.Service) *sdkmcp.Server {
	server := sdkmcp.NewServer(&sdkmcp.Implementation{
		Name:    "code-executor-service",
		Version: "1.0.0",
	}, nil)

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "execute_code",
		Description: "在沙箱中执行任意 Python 代码。代码需要定义 main 函数；function_call=true 时以 main(**inputs) 的方式调用，否则直接执行整段代码。",
	}, executeCodeHandler(svc))

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "list_templates",
		Description: "列出内置代码模板，包含每个模板的代码、描述和示例输入。",
	}, listTemplatesHandler(svc))

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "get_schema",
		Description: "根据模板名返回其输入参数的 JSON Schema（从模板的示例输入推断得出）。调用 execute_template 前建议先查询，以确定参数结构。",
	}, getSchemaHandler(svc))

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "execute_template",
		Description: "按模板名和参数执行内置模板代码，等价于 REST 的 /api/v1/execute/template/{template}。",
	}, executeTemplateHandler(svc))

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "list_morphisms",
		Description: "列出所有可组合进管道的态射（处理单元），包括内置态射和沙箱态射。",
	}, listMorphismsHandler(svc))

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "execute_pipeline",
		Description: "以沙箱模式执行一个已存在的范畴论管道。管道需先通过 REST /api/v1/category/pipelines 创建。",
	}, executePipelineHandler(svc))

	return server
}

func executeCodeHandler(svc service.Service) sdkmcp.ToolHandlerFor[ExecuteCodeIn, service.ExecuteResponse] {
	return func(ctx context.Context, _ *sdkmcp.CallToolRequest, in ExecuteCodeIn) (*sdkmcp.CallToolResult, service.ExecuteResponse, error) {
		if in.Code == "" {
			return nil, service.ExecuteResponse{}, fmt.Errorf("代码不能为空")
		}
		if in.Timeout == 0 {
			in.Timeout = 10
		}
		if in.Timeout > 60 {
			return nil, service.ExecuteResponse{}, fmt.Errorf("超时时间不能超过 60 秒")
		}

		result, err := svc.ExecuteCode(ctx, &service.ExecuteRequest{
			Code:         in.Code,
			Inputs:       in.Inputs,
			Timeout:      in.Timeout,
			FunctionCall: in.FunctionCall,
		})
		if err != nil {
			return nil, service.ExecuteResponse{}, fmt.Errorf("执行失败: %w", err)
		}
		return &sdkmcp.CallToolResult{}, *result, nil
	}
}

func listTemplatesHandler(svc service.Service) sdkmcp.ToolHandlerFor[ListTemplatesIn, map[string]any] {
	return func(ctx context.Context, _ *sdkmcp.CallToolRequest, _ ListTemplatesIn) (*sdkmcp.CallToolResult, map[string]any, error) {
		return &sdkmcp.CallToolResult{}, svc.GetTemplates(), nil
	}
}

func getSchemaHandler(svc service.Service) sdkmcp.ToolHandlerFor[GetSchemaIn, GetSchemaOut] {
	return func(ctx context.Context, _ *sdkmcp.CallToolRequest, in GetSchemaIn) (*sdkmcp.CallToolResult, GetSchemaOut, error) {
		if in.Template == "" {
			return nil, GetSchemaOut{}, fmt.Errorf("模板名称不能为空")
		}

		templates := svc.GetTemplates()
		tpl, exists := templates[in.Template]
		if !exists {
			return nil, GetSchemaOut{}, fmt.Errorf("模板不存在: %s", in.Template)
		}

		tplMap, ok := tpl.(map[string]interface{})
		if !ok {
			return nil, GetSchemaOut{}, fmt.Errorf("模板数据格式异常: %s", in.Template)
		}

		exampleInputs, _ := tplMap["inputs"].(map[string]interface{})
		schemaMap, err := schemaToMap(inferSchema(exampleInputs))
		if err != nil {
			return nil, GetSchemaOut{}, fmt.Errorf("生成 schema 失败: %w", err)
		}

		return &sdkmcp.CallToolResult{}, GetSchemaOut{Template: in.Template, Schema: schemaMap}, nil
	}
}

func executeTemplateHandler(svc service.Service) sdkmcp.ToolHandlerFor[ExecuteTemplateIn, service.ExecuteResponse] {
	return func(ctx context.Context, _ *sdkmcp.CallToolRequest, in ExecuteTemplateIn) (*sdkmcp.CallToolResult, service.ExecuteResponse, error) {
		if in.Template == "" {
			return nil, service.ExecuteResponse{}, fmt.Errorf("模板名称不能为空")
		}

		result, err := svc.ExecuteTemplate(ctx, in.Template, in.Inputs)
		if err != nil {
			return nil, service.ExecuteResponse{}, fmt.Errorf("执行失败: %w", err)
		}
		return &sdkmcp.CallToolResult{}, *result, nil
	}
}

func listMorphismsHandler(svc service.Service) sdkmcp.ToolHandlerFor[ListMorphismsIn, map[string]category.Morphism] {
	return func(ctx context.Context, _ *sdkmcp.CallToolRequest, _ ListMorphismsIn) (*sdkmcp.CallToolResult, map[string]category.Morphism, error) {
		return &sdkmcp.CallToolResult{}, svc.ListMorphisms(), nil
	}
}

func executePipelineHandler(svc service.Service) sdkmcp.ToolHandlerFor[ExecutePipelineIn, service.PipelineExecuteResponse] {
	return func(ctx context.Context, _ *sdkmcp.CallToolRequest, in ExecutePipelineIn) (*sdkmcp.CallToolResult, service.PipelineExecuteResponse, error) {
		if in.PipelineID == "" {
			return nil, service.PipelineExecuteResponse{}, fmt.Errorf("pipeline_id 不能为空")
		}

		result, err := svc.ExecutePipelineInSandbox(ctx, in.PipelineID, in.Inputs)
		if err != nil {
			return nil, service.PipelineExecuteResponse{}, fmt.Errorf("管道执行失败: %w", err)
		}
		return &sdkmcp.CallToolResult{}, *result, nil
	}
}
