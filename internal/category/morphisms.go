// internal/category/morphisms.go
package category

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// 注册内置态射
func (cs *CategorySystem) registerBuiltinMorphisms() {
	builtins := []Morphism{
		// 数学计算态射
		{
			ID:          "math_sum",
			Name:        "sum",
			SourceType:  "number_array",
			TargetType:  "math_result",
			Description: "计算数字总和",
			Timeout:     5 * time.Second,
			Process: func(obj Object) Object {
				numbers := extractNumbers(obj)
				sum := 0.0
				for _, num := range numbers {
					sum += num
				}
				return createResultObject(obj, map[string]interface{}{"sum": sum})
			},
		},
		{
			ID:          "math_average",
			Name:        "average",
			SourceType:  "number_array",
			TargetType:  "math_result",
			Description: "计算平均值",
			Timeout:     5 * time.Second,
			Process: func(obj Object) Object {
				numbers := extractNumbers(obj)
				sum := 0.0
				for _, num := range numbers {
					sum += num
				}
				avg := 0.0
				if len(numbers) > 0 {
					avg = sum / float64(len(numbers))
				}
				return createResultObject(obj, map[string]interface{}{"average": avg})
			},
		},
		{
			ID:          "math_max",
			Name:        "max",
			SourceType:  "number_array",
			TargetType:  "math_result",
			Description: "计算最大值",
			Timeout:     5 * time.Second,
			Process: func(obj Object) Object {
				numbers := extractNumbers(obj)
				if len(numbers) == 0 {
					return createResultObject(obj, map[string]interface{}{"max": 0})
				}
				max := numbers[0]
				for _, num := range numbers {
					if num > max {
						max = num
					}
				}
				return createResultObject(obj, map[string]interface{}{"max": max})
			},
		},
		// 数据转换态射
		{
			ID:          "data_json_parse",
			Name:        "json_parse",
			SourceType:  "string",
			TargetType:  "parsed_data",
			Description: "解析JSON字符串",
			Timeout:     5 * time.Second,
			Process: func(obj Object) Object {
				if str, ok := obj.Data["input"].(string); ok {
					var data interface{}
					if err := json.Unmarshal([]byte(str), &data); err == nil {
						return createResultObject(obj, map[string]interface{}{"parsed": data})
					}
				}
				return createResultObject(obj, map[string]interface{}{"error": "JSON解析失败"})
			},
		},
		{
			ID:          "data_json_stringify",
			Name:        "json_stringify",
			SourceType:  "any",
			TargetType:  "string",
			Description: "序列化为JSON",
			Timeout:     5 * time.Second,
			Process: func(obj Object) Object {
				if data, exists := obj.Data["data"]; exists {
					if jsonStr, err := json.Marshal(data); err == nil {
						return createResultObject(obj, map[string]interface{}{"json": string(jsonStr)})
					}
				}
				return createResultObject(obj, map[string]interface{}{"error": "JSON序列化失败"})
			},
		},
		// 字符串处理态射
		{
			ID:          "string_uppercase",
			Name:        "uppercase",
			SourceType:  "string",
			TargetType:  "string",
			Description: "转换为大写",
			Timeout:     5 * time.Second,
			Process: func(obj Object) Object {
				if str, ok := obj.Data["input"].(string); ok {
					return createResultObject(obj, map[string]interface{}{"result": strings.ToUpper(str)})
				}
				return obj
			},
		},
		{
			ID:          "string_lowercase",
			Name:        "lowercase",
			SourceType:  "string",
			TargetType:  "string",
			Description: "转换为小写",
			Timeout:     5 * time.Second,
			Process: func(obj Object) Object {
				if str, ok := obj.Data["input"].(string); ok {
					return createResultObject(obj, map[string]interface{}{"result": strings.ToLower(str)})
				}
				return obj
			},
		},
	}

	for _, morphism := range builtins {
		cs.morphisms[morphism.ID] = morphism
	}
}

// 辅助函数
func extractNumbers(obj Object) []float64 {
	var numbers []float64
	if nums, ok := obj.Data["numbers"].([]interface{}); ok {
		for _, num := range nums {
			if n, ok := num.(float64); ok {
				numbers = append(numbers, n)
			}
		}
	}
	return numbers
}

func createResultObject(original Object, result map[string]interface{}) Object {
	newObj := Object{
		ID:   fmt.Sprintf("%s_result", original.ID),
		Type: "execution_result",
		Data: make(map[string]interface{}),
	}
	
	// 合并数据
	for k, v := range original.Data {
		newObj.Data[k] = v
	}
	for k, v := range result {
		newObj.Data[k] = v
	}
	
	return newObj
}
