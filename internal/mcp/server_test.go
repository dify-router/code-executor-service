// internal/mcp/server_test.go
package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"code-executor-service/internal/config"
	"code-executor-service/internal/service"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// newTestClientSession 用内存传输把 client 连到一个真实的 NewServer(svc)。
// 只覆盖不需要真正调用沙箱网络端点的分支（list_templates/get_schema）；
// execute_code/execute_template/execute_pipeline 依赖外部 XAI_SANDBOX_ENDPOINT，
// 留给 README 里描述的手动验证。
func newTestClientSession(t *testing.T) (*sdkmcp.ClientSession, func()) {
	t.Helper()

	cfg := config.DefaultConfig()
	svc, err := service.NewSandboxCategoryService(cfg)
	if err != nil {
		t.Fatalf("NewSandboxCategoryService: %v", err)
	}

	server := NewServer(svc)
	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test-client", Version: "0.0.0"}, nil)

	serverTransport, clientTransport := sdkmcp.NewInMemoryTransports()

	ctx := context.Background()
	if _, err := server.Connect(ctx, serverTransport, nil); err != nil {
		t.Fatalf("server.Connect: %v", err)
	}

	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}

	return session, func() { session.Close() }
}

// callTool 调用工具并把返回的第一个 TextContent 反序列化成 map，方便断言字段。
func callTool(t *testing.T, session *sdkmcp.ClientSession, name string, args map[string]any) (*sdkmcp.CallToolResult, map[string]any) {
	t.Helper()

	res, err := session.CallTool(context.Background(), &sdkmcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", name, err)
	}
	if len(res.Content) == 0 {
		return res, nil
	}
	text, ok := res.Content[0].(*sdkmcp.TextContent)
	if !ok {
		return res, nil
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(text.Text), &out); err != nil {
		t.Fatalf("unmarshal content for %s: %v", name, err)
	}
	return res, out
}

func TestToolsAreRegistered(t *testing.T) {
	session, closeFn := newTestClientSession(t)
	defer closeFn()

	result, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}

	want := map[string]bool{
		"execute_code":     false,
		"list_templates":   false,
		"get_schema":       false,
		"execute_template": false,
		"list_morphisms":   false,
		"execute_pipeline": false,
	}
	for _, tool := range result.Tools {
		if _, ok := want[tool.Name]; ok {
			want[tool.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("tool %q not registered", name)
		}
	}
}

func TestListTemplates(t *testing.T) {
	session, closeFn := newTestClientSession(t)
	defer closeFn()

	_, out := callTool(t, session, "list_templates", map[string]any{})
	if _, ok := out["math_calculator"]; !ok {
		t.Errorf("expected math_calculator in list_templates result, got %v", out)
	}
}

func TestGetSchema(t *testing.T) {
	session, closeFn := newTestClientSession(t)
	defer closeFn()

	_, out := callTool(t, session, "get_schema", map[string]any{"template": "math_calculator"})

	schema, ok := out["schema"].(map[string]any)
	if !ok {
		t.Fatalf("expected schema object, got %v", out)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("expected schema.properties object, got %v", schema)
	}
	for _, field := range []string{"numbers", "operations"} {
		if _, ok := props[field]; !ok {
			t.Errorf("expected property %q in inferred schema, got %v", field, props)
		}
	}
}

func TestGetSchemaNotFound(t *testing.T) {
	session, closeFn := newTestClientSession(t)
	defer closeFn()

	res, err := session.CallTool(context.Background(), &sdkmcp.CallToolParams{
		Name:      "get_schema",
		Arguments: map[string]any{"template": "not_exist"},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !res.IsError {
		t.Errorf("expected IsError=true for missing template, got result=%+v", res)
	}
}
