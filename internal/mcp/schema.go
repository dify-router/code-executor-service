// internal/mcp/schema.go
package mcp

import (
	"encoding/json"
	"sort"

	"github.com/google/jsonschema-go/jsonschema"
)

// inferSchema 根据示例输入（模板的 example inputs）递归推断出一个 JSON Schema。
// 模板本身没有存储正式 schema，这是目前唯一能拿到参数结构的来源。
func inferSchema(example map[string]interface{}) *jsonschema.Schema {
	props := make(map[string]*jsonschema.Schema, len(example))
	required := make([]string, 0, len(example))
	for k, v := range example {
		props[k] = inferValueSchema(v)
		required = append(required, k)
	}
	sort.Strings(required)

	return &jsonschema.Schema{
		Type:       "object",
		Properties: props,
		Required:   required,
	}
}

func inferValueSchema(v interface{}) *jsonschema.Schema {
	switch val := v.(type) {
	case string:
		return &jsonschema.Schema{Type: "string"}
	case bool:
		return &jsonschema.Schema{Type: "boolean"}
	case float64, float32, int, int32, int64:
		return &jsonschema.Schema{Type: "number"}
	case []interface{}:
		s := &jsonschema.Schema{Type: "array"}
		if len(val) > 0 {
			s.Items = inferValueSchema(val[0])
		}
		return s
	case map[string]interface{}:
		return inferSchema(val)
	default:
		// 未知/nil 类型：不限制类型
		return &jsonschema.Schema{}
	}
}

// schemaToMap 把 *jsonschema.Schema 编组成 map[string]any，方便作为 MCP 工具的结构化输出返回。
// jsonschema.Schema 的 Type/Items 等字段带有自定义 MarshalJSON，必须走 json.Marshal 而不能直接读字段。
func schemaToMap(s *jsonschema.Schema) (map[string]interface{}, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}
