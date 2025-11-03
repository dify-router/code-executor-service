// internal/executor/template_transformer.go
package executor

import (
   	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// TemplateTransformer 模板转换器接口
type TemplateTransformer interface {
	Transform(code string, inputs map[string]interface{}) (string, string)
	ExtractResult(response string) (map[string]interface{}, error)
}

// Python3Transformer Python3 模板转换器
type Python3Transformer struct {
	resultTag string
}

func NewPython3Transformer() *Python3Transformer {
	return &Python3Transformer{
		resultTag: "<<RESULT>>",
	}
}

// Transform 转换代码为运行器脚本
func (t *Python3Transformer) Transform(code string, inputs map[string]interface{}) (string, string) {
	// 序列化输入参数
	inputsJSON, _ := json.Marshal(inputs)
	inputsBase64 := base64.StdEncoding.EncodeToString(inputsJSON)

	// 组装运行器脚本 - 修复 JSON 输出格式
	runnerScript := fmt.Sprintf(`
# declare main function
%s

import json
from base64 import b64decode

# decode and prepare input dict
inputs_obj = json.loads(b64decode('%s').decode('utf-8'))

# execute main function
output_obj = main(**inputs_obj)

# convert output to json and print - 使用双引号确保有效 JSON
output_json = json.dumps(output_obj, indent=2, ensure_ascii=False)
print("%s" + output_json + "%s")
`, code, inputsBase64, t.resultTag, t.resultTag)

	return runnerScript, ""
}

// ExtractResult 从响应中提取结果
func (t *Python3Transformer) ExtractResult(response string) (map[string]interface{}, error) {
	// 使用更灵活的正则表达式匹配
	// 匹配 <<RESULT>> 开头，<<RESULT>> 结尾的内容
	pattern := fmt.Sprintf(`%s([\s\S]*)%s`, t.resultTag, t.resultTag)
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(response)

	if len(matches) < 2 {
		// 如果标准匹配失败，尝试更宽松的匹配
		loosePattern := fmt.Sprintf(`%s(.*)`, t.resultTag)
		looseRe := regexp.MustCompile(loosePattern)
		looseMatches := looseRe.FindStringSubmatch(response)
		
		if len(looseMatches) < 2 {
			return nil, fmt.Errorf("failed to parse result: no result tag found in response. Response preview: %.200s", response)
		}
		
		// 使用宽松匹配的结果
		resultStr := strings.TrimSpace(looseMatches[1])
		fmt.Printf("   [DEBUG] 使用宽松匹配提取结果\n")
		fmt.Printf("   [DEBUG] 提取的内容: %.200s...\n", resultStr)
		
		var result map[string]interface{}
		if err := json.Unmarshal([]byte(resultStr), &result); err != nil {
			return nil, fmt.Errorf("failed to parse JSON result with loose match: %v", err)
		}
		return result, nil
	}

	resultStr := strings.TrimSpace(matches[1])
	
	// 调试输出
	fmt.Printf("   [DEBUG] 提取的 JSON 字符串长度: %d\n", len(resultStr))
	fmt.Printf("   [DEBUG] 提取的内容预览: %.200s...\n", resultStr)
	
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(resultStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON result: %v. JSON preview: %.100s", err, resultStr)
	}

	return result, nil
}
