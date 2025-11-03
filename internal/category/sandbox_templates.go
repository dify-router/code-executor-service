// internal/category/sandbox_templates.go
package category

import (
	"time"

)

// 预定义的沙箱态射模板
var SandboxMorphismTemplates = map[string]SandboxMorphismConfig{
	// 数学计算沙箱态射
	"math_advanced_stats": {
		ID:   "math_advanced_stats",
		Name: "advanced_stats",
		Code: `
def main(data):
    import statistics
    numbers = data.get('numbers', [])
    
    if not numbers:
        return {"error": "没有提供数字数据"}
    
    results = {
        "count": len(numbers),
        "sum": sum(numbers),
        "mean": statistics.mean(numbers),
        "median": statistics.median(numbers),
        "stdev": statistics.stdev(numbers) if len(numbers) > 1 else 0,
        "variance": statistics.variance(numbers) if len(numbers) > 1 else 0,
        "min": min(numbers),
        "max": max(numbers)
    }
    
    return results
`,
		SourceType:  "number_array",
		TargetType:  "advanced_stats",
		Description: "高级统计计算 - 使用Python statistics库",
		Timeout:     10 * time.Second,
	},

	// 数据转换沙箱态射
	"data_csv_parser": {
		ID:   "data_csv_parser",
		Name: "csv_parser",
		Code: `
def main(data):
    import csv
    import io
    
    csv_text = data.get('csv_text', '')
    delimiter = data.get('delimiter', ',')
    
    if not csv_text:
        return {"error": "没有提供CSV文本"}
    
    # 解析CSV
    reader = csv.DictReader(io.StringIO(csv_text), delimiter=delimiter)
    records = list(reader)
    
    return {
        "records": records,
        "count": len(records),
        "headers": list(records[0].keys()) if records else []
    }
`,
		SourceType:  "csv_string",
		TargetType:  "parsed_data",
		Description: "CSV解析器 - 将CSV文本转换为结构化数据",
		Timeout:     15 * time.Second,
	},

	// 字符串处理沙箱态射
	"text_analyzer": {
		ID:   "text_analyzer",
		Name: "text_analyzer",
		Code: `
def main(data):
    text = data.get('text', '')
    
    if not text:
        return {"error": "没有提供文本"}
    
    # 基础文本分析
    words = text.split()
    sentences = text.split('.')
    
    return {
        "char_count": len(text),
        "word_count": len(words),
        "sentence_count": len([s for s in sentences if s.strip()]),
        "avg_word_length": sum(len(word) for word in words) / len(words) if words else 0,
        "unique_words": len(set(words)),
        "most_common_words": sorted(set(words), key=lambda x: words.count(x), reverse=True)[:5]
    }
`,
		SourceType:  "text",
		TargetType:  "text_analysis",
		Description: "文本分析器 - 统计字符、单词、句子等信息",
		Timeout:     5 * time.Second,
	},
}

// RegisterSandboxMorphismTemplates 注册预定义沙箱态射模板
func (scs *SandboxCategorySystem) RegisterSandboxMorphismTemplates() error {
	for _, config := range SandboxMorphismTemplates {
		config.Executor = scs.executor // 设置执行器
		morphism := CreateSandboxMorphism(config)
		if err := scs.RegisterMorphism(morphism); err != nil {
			return err
		}
	}
	return nil
}
