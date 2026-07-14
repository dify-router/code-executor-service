go build -o bin/server ./cmd/server

## 环境变量配置

| 环境变量 | 说明 | 默认值（未设置时） |
| --- | --- | --- |
| `XAI_API_KEY` | 沙箱执行服务的 API Key | 空字符串（必须设置） |
| `XAI_SANDBOX_ENDPOINT` | 沙箱执行服务的地址 | `http://localhost/v1/sandbox/run` |
| `PORT` | 服务监听端口 | `8080` |

示例：

```bash
export XAI_API_KEY=xai-xxx
export XAI_SANDBOX_ENDPOINT=https://xai.digiwincloud.com.cn/v1/sandbox/run
export PORT=8080

./bin/server
```

## MCP 支持（Streamable HTTP）

服务同时在 `/mcp` 暴露一个 MCP (Model Context Protocol) 端点，使用官方 Go SDK
（`github.com/modelcontextprotocol/go-sdk`）+ Streamable HTTP 传输，和 REST API
跑在同一个进程/端口上。鉴权方式与 REST 一致：请求需带 `X-API-Key` header（或
`?api_key=` query 参数）。

可用工具：

| 工具 | 说明 |
| --- | --- |
| `execute_code` | 在沙箱中执行任意 Python 代码 |
| `list_templates` | 列出内置模板（代码、描述、示例输入） |
| `get_schema` | 根据模板名返回其输入参数的 JSON Schema（从示例输入推断），建议在 `execute_template` 之前调用 |
| `execute_template` | 按模板名+参数执行内置模板 |
| `list_morphisms` | 列出可组合进管道的态射（含沙箱态射） |
| `execute_pipeline` | 以沙箱模式执行一个已存在的管道（管道需先通过 REST `/api/v1/category/pipelines` 创建） |

MCP client 配置示例（如 Claude Code 的 `.mcp.json`）：

```json
{
  "mcpServers": {
    "code-executor": {
      "url": "http://localhost:8080/mcp",
      "headers": {
        "X-API-Key": "default-api-key"
      }
    }
  }
}
```

路由注册/管理、pipeline 的创建/组合、动态沙箱态射注册目前仍只在 REST API 提供，未来有需要再补充对应的 MCP 工具。

curl http://localhost:8080/api/v1/health 



curl -X POST http://localhost:8080/api/v1/execute \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "code": "def main(numbers): return {\"sum\": sum(numbers), \"count\": len(numbers)}",
    "inputs": {"numbers": [1,2,3,4,5]},
    "function_call": true
  }'




curl -X POST http://localhost:8080/api/v1/execute/template/math_calculator \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "numbers": [1,2,3,4,5],
    "operations": ["sum", "average"]
  }'



获取模板列表

curl http://localhost:8080/api/v1/templates \
-H "X-API-Key: default-api-key" 

{
	"success": true,
	"data": {
		"data_analyzer": {
			"code": "\ndef main(dataset: dict):\n    import json, math\n    data = dataset.get(\"data\", [])\n    analysis_type = dataset.get(\"analysis_type\", \"basic\")\n    results = {\"data_count\": len(data), \"analysis_type\": analysis_type}\n    if data:\n        if analysis_type == \"basic\":\n            results.update({\"sum\": sum(data), \"mean\": sum(data) / len(data), \"max\": max(data), \"min\": min(data)})\n        elif analysis_type == \"statistical\":\n            mean = sum(data) / len(data)\n            variance = sum((x - mean) ** 2 for x in data) / len(data)\n            results.update({\"mean\": mean, \"variance\": variance, \"std_dev\": math.sqrt(variance), \"range\": max(data) - min(data)})\n    return results\n",
			"description": "数据分析器 - 支持基础统计和高级统计分析",
			"inputs": {
				"dataset": {
					"analysis_type": "statistical",
					"data": [10, 20, 30, 40, 50]
				}
			}
		},
		"math_calculator": {
			"code": "\ndef main(numbers: list, operations: list):\n    import json\n    results = {}\n    for op in operations:\n        if op == \"sum\":\n            results[\"sum\"] = sum(numbers)\n        elif op == \"average\":\n            results[\"average\"] = sum(numbers) / len(numbers)\n        elif op == \"max\":\n            results[\"max\"] = max(numbers)\n        elif op == \"min\":\n            results[\"min\"] = min(numbers)\n        elif op == \"product\":\n            product = 1\n            for num in numbers:\n                product *= num\n            results[\"product\"] = product\n    results[\"count\"] = len(numbers)\n    return results\n",
			"description": "数学计算器 - 支持求和、平均值、最大值、最小值、乘积计算",
			"inputs": {
				"numbers": [1, 2, 3, 4, 5],
				"operations": ["sum", "average", "max", "min", "product"]
			}
		},
		"order_analyzer": {
			"code": "\ndef main(orders: list, date_filter: str = None, min_amount: float = 0):\n    import json\n    filtered_orders = []\n    total_revenue = 0\n    for order in orders:\n        amount = order.get(\"amount\", 0)\n        if amount \u003e= min_amount:\n            order_date = order.get(\"date\", \"\")\n            if not date_filter or order_date \u003e= date_filter:\n                filtered_orders.append(order)\n                total_revenue += amount\n    avg_order_value = total_revenue / len(filtered_orders) if filtered_orders else 0\n    return {\n        \"total_orders\": len(orders),\n        \"filtered_orders\": len(filtered_orders),\n        \"total_revenue\": round(total_revenue, 2),\n        \"average_order_value\": round(avg_order_value, 2),\n        \"filter_criteria\": {\"date_filter\": date_filter, \"min_amount\": min_amount}\n    }\n",
			"description": "订单分析器 - 支持订单过滤和统计分析",
			"inputs": {
				"date_filter": "2024-01-16",
				"min_amount": 100,
				"orders": [{
					"amount": 150,
					"customer": "Alice",
					"date": "2024-01-15",
					"id": 1
				}, {
					"amount": 75.5,
					"customer": "Bob",
					"date": "2024-01-16",
					"id": 2
				}]
			}
		}
	}
}


curl -X POST http://localhost:8080/api/v1/execute \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "code": "def main(numbers): return {\"sum\": sum(numbers), \"count\": len(numbers)}",
    "inputs": {"numbers": [1,2,3,4,5]},
    "function_call": true
  }'



curl -X POST http://localhost:8080/api/routes/register \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "path": "/api/greeting/{name}",
    "method": "GET", 
    "code": "def main(name): return {\"message\": f\"Hello, {name}!\"}",
    "description": "问候接口",
    "timeout": 5
  }'

# 使用动态路由
curl http://localhost:8080/api/greeting/World

# 响应: {"success":true,"data":{"message":"Hello, World!"},"timestamp":1698594000}



1. 检查当前路由列表（应该能看到新注册的路由）

curl -X GET http://localhost:8080/api/v1/routes \
  -H "X-API-Key: default-api-key"




2. # 注册计算器路由
curl -X POST http://localhost:8080/api/v1/routes \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "path": "/api/calculator",
    "method": "POST",
    "code": "def main(a, b): return {\"sum\": a + b, \"difference\": a - b, \"product\": a * b}",
    "description": "计算器接口",
    "timeout": 5
  }'


3. # 注册带参数的路由
curl -X POST http://localhost:8080/api/v1/routes \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "path": "/api/greeting/{name}",
    "method": "GET", 
    "code": "def main(name): return {\"message\": f\"Hello, {name}!\"}",
    "description": "个性化问候接口",
    "timeout": 5
  }'





(base) davidlee@H-00949 code-executor-service % curl -X POST http://localhost:8080/api/v1/routes/execute \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "method": "GET",
    "path": "/api/greeting/{name}",
    "inputs": {"name": "Alice"}
  }'
{"success":true,"data":{"success":true,"result":{"message":"Hello, Alice!"},"type":"function"}}



curl -X POST http://localhost:8080/api/v1/routes \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "path": "/api/calculator",
    "method": "POST",
    "code": "def main(a, b): return {\"sum\": a + b, \"difference\": a - b, \"product\": a * b}",
    "description": "计算器接口",
    "timeout": 5
  }'
{"success":true,"data":{"message":"路由注册成功","route":{"path":"/api/calculator","method":"POST","code":"def main(a, b): return {\"sum\": a + b, \"difference\": a - b, \"product\": a * b}","description":"计算器接口","timeout":5,"function_call":true,"created_at":1762159662}}}


curl -X POST http://localhost:8080/api/v1/routes/execute \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "method": "POST",
    "path": "/api/calculator",
    "inputs": {"a": 15, "b": 3}
  }'
{"success":true,"data":{"success":true,"result":{"difference":12,"product":45,"sum":18},"type":"function"}}



curl -X POST http://localhost:8080/api/v1/routes \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "path": "/api/greeting",
    "method": "GET",
    "code": "def main(name=\"World\"): return {\"message\": f\"Hello, {name}!\"}",
    "description": "问候接口",
    "timeout": 5
  }'


  curl -X GET "http://localhost:8080/api/greeting?name=David" \
  -H "X-API-Key: default-api-key"


通过 API 执行端点正常工作的方式：

curl -X POST http://localhost:8080/api/v1/routes/execute \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "method": "GET",
    "path": "/api/greeting/{name}",
    "inputs": {"name": "David"}
  }'



1. API 执行端点 (/api/v1/routes/execute) 开发测试

curl -X POST http://localhost:8080/api/v1/routes/execute \
  -d '{
    "method": "GET",
    "path": "/api/greeting/{name}",
    "inputs": {"name": "David"}
  }'


2. 直接动态路由执行 (/api/*)
curl -X GET "http://localhost:8080/api/greeting/David"

特性	直接执行	API执行端点
HTTP方法	实际方法 (GET/POST)	总是 POST
参数传递	路径参数 + 查询参数	JSON body
使用场景	生产API调用	开发测试
灵活性	较低	较高



路径参数（RESTful风格）

bash
# 注册
/api/users/{id}
/api/products/{category}/{id}
/api/orders/{userId}/{orderId}

# 访问
/api/users/123
/api/products/electronics/456
/api/orders/789/101112



您的代码执行器服务现在具有完整的企业级功能：

✅ 核心代码执行引擎
✅ 动态路由注册系统
✅ RESTful路径参数支持
✅ 查询参数支持
✅ 请求体参数支持
✅ API管理接口
✅ 认证安全
✅ 模板系统









这种动态路由注册系统：

完全动态 - 运行时注册路由，无需重启
代码即配置 - 路由定义包含执行代码
灵活的参数处理 - 支持多种参数来源
标准化响应 - 统一的成功/错误响应格式
完整的生命周期 - 注册、列表、删除
类型安全 - 可选的参数模板验证
用户可以通过简单的API调用来动态创建和管理路由，非常适合需要快速原型开发和灵活API管理的场景。


-------------------------------------------------------------

测试范畴论API

1. 健康检查

curl http://localhost:8080/api/v1/health
{"success":true,"data":{"features":["code_execution","dynamic_routes","category_pipelines","sandbox_execution"],"status":"healthy","timestamp":1762225112,"version":"1.0.0"}}

2. 查看可用态射

curl http://localhost:8080/api/v1/category/morphisms

{"success":true,"data":{"data_csv_parser":{"id":"data_csv_parser","name":"csv_parser","source_type":"csv_string","target_type":"parsed_data","description":"CSV解析器 - 将CSV文本转换为结构化数据","timeout":15000000000},"data_json_parse":{"id":"data_json_parse","name":"json_parse","source_type":"string","target_type":"parsed_data","description":"解析JSON字符串","timeout":5000000000},"data_json_stringify":{"id":"data_json_stringify","name":"json_stringify","source_type":"any","target_type":"string","description":"序列化为JSON","timeout":5000000000},"math_advanced_stats":{"id":"math_advanced_stats","name":"advanced_stats","source_type":"number_array","target_type":"advanced_stats","description":"高级统计计算 - 使用Python statistics库","timeout":10000000000},"math_average":{"id":"math_average","name":"average","source_type":"number_array","target_type":"math_result","description":"计算平均值","timeout":5000000000},"math_max":{"id":"math_max","name":"max","source_type":"number_array","target_type":"math_result","description":"计算最大值","timeout":5000000000},"math_sum":{"id":"math_sum","name":"sum","source_type":"number_array","target_type":"math_result","description":"计算数字总和","timeout":5000000000},"string_lowercase":{"id":"string_lowercase","name":"lowercase","source_type":"string","target_type":"string","description":"转换为小写","timeout":5000000000},"string_uppercase":{"id":"string_uppercase","name":"uppercase","source_type":"string","target_type":"string","description":"转换为大写","timeout":5000000000},"text_analyzer":{"id":"text_analyzer","name":"text_analyzer","source_type":"text","target_type":"text_analysis","description":"文本分析器 - 统计字符、单词、句子等信息","timeout":5000000000}}}


3. 创建数学分析管道

  curl -X POST http://localhost:8080/api/v1/category/pipelines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "数学分析器",
    "description": "执行数学计算的范畴论管道",
    "morphism_ids": ["math_sum", "math_average", "math_max"]
  }'
{"success":true,"data":{"message":"管道创建成功","pipeline_id":"pipeline_数学分析器_1762225242222413000"}}
(base) davidlee@H-00949 ~ %

4. 查看创建的管道

curl http://localhost:8080/api/v1/category/pipelines
{"success":true,"data":{"pipeline_数学分析器_1762225242222413000":{"id":"pipeline_数学分析器_1762225242222413000","name":"数学分析器","description":"执行数学计算的范畴论管道","composition":{"id":"composition_composition_数学分析器_1762225242222407000_1762225242222409000","name":"composition_数学分析器_1762225242222407000","morphisms":[{"id":"math_sum","name":"sum","source_type":"number_array","target_type":"math_result","description":"计算数字总和","timeout":5000000000},{"id":"math_average","name":"average","source_type":"number_array","target_type":"math_result","description":"计算平均值","timeout":5000000000},{"id":"math_max","name":"max","source_type":"number_array","target_type":"math_result","description":"计算最大值","timeout":5000000000}]},"input_type":"number_array","output_type":"math_result","created_at":1762225242}}}

5. 执行范畴论管道


 curl -X POST http://localhost:8080/api/v1/category/pipelines/execute \
  -H "Content-Type: application/json" \
  -d '{
    "pipeline_id": "pipeline_数学分析器_1762268758156295000",
    "inputs": {
      "numbers": [10, 20, 30, 40, 50]
    }
  }'
{"success":false,"error":"管道执行失败: 管道不存在: pipeline_数学分析器_1762225242222413000"}






验证范畴论优势

让我们创建一个更复杂的管道来展示范畴论的组合优势：

创建数据处理管道
 curl -X POST http://localhost:8080/api/v1/category/pipelines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "数据处理管道",
    "description": "JSON解析和数学计算的组合管道",
    "morphism_ids": ["data_json_parse", "math_sum", "math_average"]
  }'
{"success":true,"data":{"message":"管道创建成功","pipeline_id":"pipeline_数据处理管道_1762225561585876000"}}


执行复杂数据处理


bash
curl -X POST http://localhost:8080/api/v1/category/pipelines/execute \
  -H "Content-Type: application/json" \
  -d '{
    "pipeline_id": "pipeline_数据处理管道_1762268815339603000",
    "inputs": {
      "input": "{\"numbers\": [1, 2, 3, 4, 5]}"
    }
  }'


{"success":false,"error":"管道执行失败: 管道不存在: pipeline_数据处理管道_1762225561585876000"}


范畴论优势验证

通过测试，您可以验证以下优势：

🎯 组合性 - 轻松组合不同的处理单元
📊 可观测性 - 每个步骤都有详细追踪
🛡️ 类型安全 - 态射间的类型传递是安全的
🔧 动态性 - 运行时创建和修改管道




# 注册沙箱态射
curl -X POST http://localhost:8080/api/v1/category/sandbox-morphisms \
  -H "Content-Type: application/json" \
  -d '{
    "id": "custom_calculation",
    "name": "custom_calc", 
    "code": "def main(data): return {'result': data.get('value', 0) * 2}",
    "description": "自定义计算"
  }'


沙箱执行优势

🛡️ 安全隔离 - 代码在沙箱中执行，保护主服务
🔒 资源限制 - 限制CPU、内存、网络使用
⏱️ 超时控制 - 防止无限循环和长时间运行
🚫 错误隔离 - 沙箱崩溃不影响主服务
📊 执行统计 - 完整的性能和安全监控
现在您的范畴论管道将在安全的沙箱环境中执行！



🎯 核心概念区别

维度	态射 (Morphism)	模板 (Template)
数学基础	范畴论中的基本构件	工程实践中的代码复用模式
组合方式	数学组合 (f ∘ g)	参数替换和代码生成
执行环境	Go内存 或 沙箱	总是在沙箱中执行
类型安全	编译时类型检查	运行时类型检查
复用粒度	函数级别	完整程序级别


1. 态射 (Morphism)

go
// 范畴论态射 - 数学抽象
type Morphism struct {
    ID          string
    Name        string  
    SourceType  string  // 输入类型
    TargetType  string  // 输出类型
    Process     func(Object) Object  // 处理函数
    Description string
}

// 示例：数学求和态射
var MathSumMorphism = Morphism{
    ID:          "math_sum",
    SourceType:  "number_array", 
    TargetType:  "math_result",
    Process: func(obj Object) Object {
        numbers := extractNumbers(obj)
        sum := 0.0
        for _, num := range numbers {
            sum += num
        }
        return createResultObject(obj, map[string]interface{}{"sum": sum})
    },
    Description: "计算数字总和",
}

2. 模板 (Template)

go
// 代码模板 - 工程实践
type CodeTemplate struct {
    Code        string                 // 完整的Python代码
    Description string                 // 模板描述
    Inputs      map[string]interface{} // 示例输入
}

// 示例：数学计算器模板
var MathCalculatorTemplate = CodeTemplate{
    Code: `
def main(numbers: list, operations: list):
    import json
    results = {}
    for op in operations:
        if op == "sum":
            results["sum"] = sum(numbers)
        elif op == "average":
            results["average"] = sum(numbers) / len(numbers)
        elif op == "max":
            results["max"] = max(numbers)
        elif op == "min":
            results["min"] = min(numbers)
        elif op == "product":
            product = 1
            for num in numbers:
                product *= num
            results["product"] = product
    results["count"] = len(numbers)
    return results
`,
    Description: "数学计算器 - 支持多种计算操作",
    Inputs: map[string]interface{}{
        "numbers":    []interface{}{1, 2, 3, 4, 5},
        "operations": []interface{}{"sum", "average", "max", "min", "product"},
    },
}



态射的使用场景

go
// 1. 构建可组合的管道
pipeline := system.Compose(
    ValidateInputMorphism,     // 验证输入
    TransformDataMorphism,     // 数据转换  
    CalculateMetricsMorphism,  // 计算指标
    FormatOutputMorphism       // 格式化输出
)

// 2. 类型安全的执行
result := pipeline.Execute(input) // 编译时类型检查

// 3. 详细的执行追踪
// 返回每个态射的输入输出和耗时
模板的使用场景

bash
# 1. 直接执行完整逻辑
curl -X POST http://localhost:8080/api/v1/execute/template/math_calculator \
  -H "Content-Type: application/json" \
  -d '{
    "numbers": [1, 2, 3, 4, 5],
    "operations": ["sum", "average"]
  }'

# 2. 快速原型开发
# 使用预定义的业务逻辑模板
🔄 执行流程对比

态射执行流程

text
输入 → [态射A] → 中间结果 → [态射B] → 中间结果 → [态射C] → 输出
    ↓          ↓              ↓          ↓              ↓
  类型检查   类型检查        类型检查   类型检查        类型检查
模板执行流程

text
输入 → [沙箱执行完整Python代码] → 输出
                    ↓
               运行时类型检查

态射架构

text
应用层: 业务管道 (组合多个态射)
    ↓
服务层: 范畴系统 (管理态射和组合)
    ↓  
核心层: 态射 (纯函数，类型安全)
    ↓
执行层: Go运行时 或 沙箱
模板架构

text
应用层: API调用 (直接执行模板)
    ↓
服务层: 模板管理器 (存储和检索)
    ↓
执行层: 沙箱 (执行完整Python代码)
💡 实际例子对比

用态射实现订单处理

go
// 构建订单处理管道
orderPipeline := system.Compose(
    ValidateOrderMorphism,      // 验证订单
    CalculateTaxMorphism,       // 计算税费
    ApplyDiscountMorphism,      // 应用折扣
    CheckInventoryMorphism,     // 检查库存
    CreateOrderMorphism         // 创建订单
)

// 执行管道
result := orderPipeline.Execute(orderInput)
// 每个步骤都有完整追踪和类型安全
用模板实现订单处理

python
# 订单处理模板 (single_template.py)
def main(order_data):
    # 验证订单
    if not validate_order(order_data):
        return {"error": "无效订单"}
    
    # 计算税费
    tax = calculate_tax(order_data)
    
    # 应用折扣  
    discount = apply_discount(order_data)
    
    # 检查库存
    inventory_status = check_inventory(order_data)
    
    # 创建订单
    order_result = create_order(order_data, tax, discount)
    
    return order_result

# 一次性执行所有逻辑
🎯 优势对比

态射的优势

🎯 组合性 - 像乐高一样任意组合
🛡️ 类型安全 - 编译时错误检测
📊 可观测性 - 每个步骤都可追踪
🔧 复用性 - 态射可在多个管道中复用
⚡ 性能 - 可能更高效（Go执行）
模板的优势

🚀 开发速度 - 快速实现复杂逻辑
🐍 灵活性 - 完整的Python表达能力
🔗 依赖管理 - 可以包含复杂依赖
📝 业务逻辑 - 适合实现完整业务流
🛡️ 安全 - 总是在沙箱中执行
🔄 如何选择

使用态射当：

需要数学保证的组合性
需要类型安全和编译时检查
需要详细的执行追踪
处理流程可以分解为独立步骤
性能是关键考量
使用模板当：

需要快速实现复杂业务逻辑
逻辑难以分解为独立步骤
需要完整的Python生态系统
开发速度比性能更重要
逻辑相对稳定，不需要频繁重组
🏗️ 最佳实践

混合使用模式

go
// 使用态射构建核心处理流程
corePipeline := system.Compose(
    DataValidationMorphism,
    DataTransformationMorphism, 
    BusinessLogicMorphism
)

// 在关键业务逻辑处使用模板
var BusinessLogicMorphism = Morphism{
    Process: func(obj Object) Object {
        // 调用业务逻辑模板
        return executeBusinessTemplate(obj, "advanced_calculation")
    },
}
✅ 总结

态射是数学抽象，关注组合性和类型安全
模板是工程实践，关注开发效率和灵活性
在您的代码执行器中：

态射用于构建可靠、可观测的处理管道
模板用于快速实现复杂的业务逻辑
两者互补，共同构成了一个完整的企业级代码执行平台！



执行流程

text
输入 → [Go态射] → 中间结果 → [沙箱态射] → 中间结果 → [Go态射] → 输出
    ↓           ↓               ↓               ↓           ↓
 类型检查    类型检查       沙箱环境执行     类型检查    类型检查
              ↓                   ↓
            Go内存            安全隔离的
                            Python沙箱
✅ 最佳实践场景

适合使用沙箱态射的情况：

复杂计算 - 需要Python数学库（numpy, pandas）
外部调用 - HTTP请求、数据库查询
文本处理 - 复杂的正则表达式、NLP
数据转换 - CSV/JSON解析、数据清洗
业务逻辑 - 复杂的条件判断和业务规则
适合使用Go态射的情况：

简单转换 - 基础数据类型转换
高性能 - 需要极致性能的简单操作
资源敏感 - 避免沙箱启动开销
类型严格 - 需要编译时类型安全
🏆 总结

沙箱态射 = 模板的灵活性 + 态射的组合性

通过将模板代码封装为态射，您获得了：

✅ 数学组合性 - 可以任意组合沙箱态射和Go态射
✅ 类型安全 - 编译时类型检查
✅ 沙箱安全 - 代码在隔离环境中执行
✅ 完整可观测性 - 每个步骤都有详细追踪
✅ Python表达能力 - 可以使用完整的Python生态系统
这确实是结合两者优势的最佳方案！



动态沙箱态射的使用方式

1. 在管道中组合使用

创建动态沙箱态射后，它可以像普通态射一样被组合到管道中：

bash
# 1. 首先创建动态沙箱态射
curl -X POST http://localhost:8080/api/v1/category/sandbox-morphisms/dynamic \
  -H "Content-Type: application/json" \
  -d '{
    "id": "custom_filter",
    "name": "custom_filter", 
    "code": "def main(data):\n    numbers = data.get('numbers', [])\n    threshold = data.get('threshold', 10)\n    filtered = [x for x in numbers if x > threshold]\n    return {'filtered': filtered, 'count': len(filtered), 'threshold': threshold}",
    "source_type": "number_array",
    "target_type": "filtered_data",
    "description": "自定义数字过滤器",
    "timeout": 10
  }'

# 2. 创建使用该态射的管道
curl -X POST http://localhost:8080/api/v1/category/pipelines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "过滤分析管道",
    "description": "先过滤数据再进行分析",
    "morphism_ids": ["sandbox_custom_filter", "math_sum", "math_average"]
  }'

# 3. 执行管道（会自动在沙箱中执行自定义态射）
curl -X POST http://localhost:8080/api/v1/category/pipelines/execute \
  -H "Content-Type: application/json" \
  -d '{
    "pipeline_id": "pipeline_过滤分析管道_xxx",
    "inputs": {
      "numbers": [5, 15, 25, 35, 45],
      "threshold": 20
    }
  }'
2. 直接作为独立态射使用

bash
# 创建数据处理沙箱态射
curl -X POST http://localhost:8080/api/v1/category/sandbox-morphisms/dynamic \
  -H "Content-Type: application/json" \
  -d '{
    "id": "data_enricher",
    "name": "data_enricher",
    "code": "def main(data):\n    import datetime\n    result = data.copy()\n    result['processed_at'] = datetime.datetime.now().isoformat()\n    result['enriched'] = True\n    if 'value' in data:\n        result['doubled_value'] = data['value'] * 2\n    return result",
    "source_type": "any",
    "target_type": "enriched_data", 
    "description": "数据增强器 - 添加时间戳和处理标记",
    "timeout": 5
  }'

# 在现有管道中使用这个新态射
curl -X POST http://localhost:8080/api/v1/category/pipelines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "数据增强管道",
    "description": "处理数据并添加元信息",
    "morphism_ids": ["data_json_parse", "sandbox_data_enricher", "data_json_stringify"]
  }'
3. 查看和使用已创建的态射

bash
# 查看所有可用的态射（包括动态创建的）
curl http://localhost:8080/api/v1/category/morphisms

# 响应会包含动态创建的沙箱态射：
# {
#   "sandbox_custom_filter": {...},
#   "sandbox_data_enricher": {...},
#   "math_sum": {...},
#   ...
# }
🔧 实际业务场景示例

场景1：电商价格处理管道

bash
# 1. 创建价格处理沙箱态射
curl -X POST http://localhost:8080/api/v1/category/sandbox-morphisms/dynamic \
  -H "Content-Type: application/json" \
  -d '{
    "id": "price_calculator",
    "name": "price_calculator",
    "code": "def main(data):\n    base_price = data.get('base_price', 0)\n    tax_rate = data.get('tax_rate', 0.1)\n    discount = data.get('discount', 0)\n    \n    tax_amount = base_price * tax_rate\n    final_price = base_price + tax_amount - discount\n    \n    return {\n        'base_price': base_price,\n        'tax_rate': tax_rate,\n        'tax_amount': round(tax_amount, 2),\n        'discount': discount,\n        'final_price': round(final_price, 2)\n    }",
    "source_type": "price_data",
    "target_type": "calculated_price",
    "description": "价格计算器 - 计算税费和最终价格",
    "timeout": 5
  }'

# 2. 创建价格验证沙箱态射  
curl -X POST http://localhost:8080/api/v1/category/sandbox-morphisms/dynamic \
  -H "Content-Type: application/json" \
  -d '{
    "id": "price_validator",
    "name": "price_validator",
    "code": "def main(data):\n    price = data.get('final_price', 0)\n    min_price = data.get('min_price', 0)\n    max_price = data.get('max_price', 10000)\n    \n    is_valid = min_price <= price <= max_price\n    \n    return {\n        'is_valid': is_valid,\n        'validation_message': '价格有效' if is_valid else f'价格必须在 {min_price} 和 {max_price} 之间',\n        'checked_price': price\n    }",
    "source_type": "calculated_price", 
    "target_type": "validation_result",
    "description": "价格验证器 - 检查价格是否在合理范围内",
    "timeout": 5
  }'

# 3. 创建完整的订单处理管道
curl -X POST http://localhost:8080/api/v1/category/pipelines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "订单价格处理",
    "description": "计算价格并验证",
    "morphism_ids": ["sandbox_price_calculator", "sandbox_price_validator"]
  }'

# 4. 执行价格处理
curl -X POST http://localhost:8080/api/v1/category/pipelines/execute \
  -H "Content-Type: application/json" \
  -d '{
    "pipeline_id": "pipeline_订单价格处理_xxx",
    "inputs": {
      "base_price": 100,
      "tax_rate": 0.08,
      "discount": 10,
      "min_price": 50,
      "max_price": 200
    }
  }'
场景2：数据清洗和分析管道

bash
# 1. 创建数据清洗沙箱态射
curl -X POST http://localhost:8080/api/v1/category/sandbox-morphisms/dynamic \
  -H "Content-Type: application/json" \
  -d '{
    "id": "data_cleaner",
    "name": "data_cleaner", 
    "code": "def main(data):\n    numbers = data.get('numbers', [])\n    # 移除空值和异常值\n    cleaned = [x for x in numbers if x is not None and isinstance(x, (int, float)) and -1000 <= x <= 1000]\n    removed_count = len(numbers) - len(cleaned)\n    \n    return {\n        'cleaned_numbers': cleaned,\n        'original_count': len(numbers),\n        'cleaned_count': len(cleaned),\n        'removed_count': removed_count,\n        'cleaning_notes': f'移除了 {removed_count} 个无效数据点'\n    }",
    "source_type": "raw_data",
    "target_type": "cleaned_data",
    "description": "数据清洗器 - 清理无效数据",
    "timeout": 10
  }'

# 2. 创建复杂管道
curl -X POST http://localhost:8080/api/v1/category/pipelines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "数据清洗分析",
    "description": "清洗数据后进行统计分析",
    "morphism_ids": ["sandbox_data_cleaner", "math_sum", "math_average", "math_max", "math_min"]
  }'

# 3. 执行数据清洗和分析
curl -X POST http://localhost:8080/api/v1/category/pipelines/execute \
  -H "Content-Type: application/json" \
  -d '{
    "pipeline_id": "pipeline_数据清洗分析_xxx", 
    "inputs": {
      "numbers": [10, 20, None, 30, -9999, 40, \"invalid\", 50]
    }
  }'
🔄 混合使用模式

Go态射 + 沙箱态射混合管道

bash
# 创建混合管道 - 充分利用两者优势
curl -X POST http://localhost:8080/api/v1/category/pipelines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "混合处理管道",
    "description": "Go态射处理简单转换，沙箱态射处理复杂逻辑",
    "morphism_ids": [
      "data_json_parse",           # Go态射：快速JSON解析
      "sandbox_data_enricher",     # 沙箱态射：复杂数据增强
      "math_sum",                  # Go态射：高性能数学计算
      "sandbox_custom_filter",     # 沙箱态射：自定义过滤逻辑
      "data_json_stringify"        # Go态射：快速JSON序列化
    ]
  }'
📊 执行结果分析

当执行包含动态沙箱态射的管道时，您会看到详细的执行追踪：

json
{
  "success": true,
  "output": {
    "filtered": [25, 35, 45],
    "count": 3,
    "threshold": 20,
    "sum": 105,
    "average": 35
  },
  "steps": [
    {
      "morphism_id": "sandbox_custom_filter",
      "input": {"numbers": [5,15,25,35,45], "threshold": 20},
      "output": {"filtered": [25,35,45], "count": 3, "threshold": 20},
      "duration": "15ms",
      "execution_env": "sandbox"  // 标记为沙箱执行
    },
    {
      "morphism_id": "math_sum", 
      "input": {"filtered": [25,35,45], "count": 3, "threshold": 20},
      "output": {"filtered": [25,35,45], "count": 3, "threshold": 20, "sum": 105},
      "duration": "2ms",
      "execution_env": "go"  // 标记为Go执行
    },
    {
      "morphism_id": "math_average",
      "input": {"filtered": [25,35,45], "count": 3, "threshold": 20, "sum": 105},
      "output": {"filtered": [25,35,45], "count": 3, "threshold": 20, "sum": 105, "average": 35},
      "duration": "1ms", 
      "execution_env": "go"
    }
  ],
  "duration": "25ms",
  "pipeline_id": "pipeline_过滤分析管道_xxx",
  "sandbox_steps": 1,     // 沙箱执行步骤数
  "go_steps": 2           // Go执行步骤数
}
🎯 动态沙箱态射的优势

1. 快速原型开发

bash
# 快速创建业务逻辑态射
# 无需重新编译部署，立即生效
2. 复杂逻辑封装

python
# 可以在沙箱态射中使用任何Python库
import pandas as pd
import numpy as np
from sklearn.preprocessing import StandardScaler
3. 安全执行

go
// 即使沙箱态射代码有问题，也不会影响主服务
// 错误被隔离在沙箱环境中
4. 类型安全组合

go
// 动态沙箱态射仍然参与类型检查
morphism.SourceType = "number_array"  // 输入类型约束
morphism.TargetType = "filtered_data" // 输出类型保证
🚀 最佳实践

适合动态沙箱态射的场景：

业务规则 - 复杂的条件判断逻辑
数据转换 - 需要Python库支持的转换
外部集成 - API调用、文件处理
算法实现 - 机器学习、统计分析
快速实验 - 快速验证业务想法
适合Go态射的场景：

简单转换 - 基础数据类型操作
高性能 - 需要极致性能的操作
资源敏感 - 避免沙箱启动开销
核心逻辑 - 需要编译时保证的逻辑
通过动态沙箱态射，您可以获得Python的灵活性和表达能力，同时保持范畴论的类型安全和组合性优势！

# 注册用户订单创建接口 - 混合参数路由
curl -X POST http://localhost:8080/api/v1/routes \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "path": "/api/users/{userId}/orders",
    "method": "POST",
    "code": "def main(userId, currency, notify, items, shipping_address, discount_code=None): 
    import json
    # 计算总金额
    total_amount = 0
    for item in items:
        total_amount += item.get(\"price\", 0) * item.get(\"quantity\", 1)
    
    # 应用折扣
    if discount_code == \"SAVE10\":
        total_amount = total_amount * 0.9
    
    # 构建响应
    result = {
        \"user_id\": userId,
        \"order_id\": f\"ORD{int(__import__(\"time\").time() * 1000)}\",
        \"currency\": currency,
        \"notify_customer\": notify,
        \"items\": items,
        \"shipping_address\": shipping_address,
        \"total_amount\": round(total_amount, 2),
        \"discount_applied\": discount_code if discount_code else \"none\"
    }
    
    # 如果需要通知，模拟发送通知
    if notify:
        result[\"notification\"] = f\"订单确认邮件已发送至用户 {userId}\"
    
    return result",
    "description": "创建用户订单 - 混合参数测试接口",
    "timeout": 5
  }'


注册混合参数

curl -X POST http://localhost:8080/api/v1/routes \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{"path": "/api/users/{userId}/orders", "method": "POST", "code": "def main(userId, currency, notify, items, shipping_address, discount_code=None): import json; total_amount = 0; [total_amount := total_amount + item.get(\"price\", 0) * item.get(\"quantity\", 1) for item in items]; total_amount = total_amount * 0.9 if discount_code == \"SAVE10\" else total_amount; result = {\"user_id\": userId, \"order_id\": f\"ORD{userId}{len(items)}\", \"currency\": currency, \"notify_customer\": notify, \"items\": items, \"shipping_address\": shipping_address, \"total_amount\": round(total_amount, 2), \"discount_applied\": discount_code if discount_code else \"none\"}; result[\"notification\"] = f\"订单确认邮件已发送至用户 {userId}\" if notify else \"\"; return result", "description": "创建用户订单 - 混合参数测试接口", "timeout": 5}'


测试：

  curl -X POST "http://localhost:8080/api/users/12345/orders?currency=USD&notify=true" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: default-api-key" \
  -d '{
    "items": [
      {"product_id": "P1001", "name": "MacBook Pro", "price": 1999.99, "quantity": 1},
      {"product_id": "P1002", "name": "AirPods", "price": 249.99, "quantity": 2}
    ],
    "shipping_address": "123 Main St, New York, NY 10001",
    "discount_code": "SAVE10"
  }'






态射执行流程

text
输入 → [态射A] → 中间结果 → [态射B] → 中间结果 → [态射C] → 输出
    ↓          ↓              ↓          ↓              ↓
  类型检查   类型检查        类型检查   类型检查        类型检查

模板执行流程

text
输入 → [沙箱执行完整Python代码] → 输出
                    ↓
               运行时类型检查



态射架构

text
应用层: 业务管道 (组合多个态射)
    ↓
服务层: 范畴系统 (管理态射和组合)
    ↓  
核心层: 态射 (纯函数，类型安全)
    ↓
执行层: Go运行时 或 沙箱


模板架构

text
应用层: API调用 (直接执行模板)
    ↓
服务层: 模板管理器 (存储和检索)
    ↓
执行层: 沙箱 (执行完整Python代码)



用态射实现订单处理

go
// 构建订单处理管道
orderPipeline := system.Compose(
    ValidateOrderMorphism,      // 验证订单
    CalculateTaxMorphism,       // 计算税费
    ApplyDiscountMorphism,      // 应用折扣
    CheckInventoryMorphism,     // 检查库存
    CreateOrderMorphism         // 创建订单
)

// 执行管道
result := orderPipeline.Execute(orderInput)
// 每个步骤都有完整追踪和类型安全



用模板实现订单处理

python
# 订单处理模板 (single_template.py)
def main(order_data):
    # 验证订单
    if not validate_order(order_data):
        return {"error": "无效订单"}
    
    # 计算税费
    tax = calculate_tax(order_data)
    
    # 应用折扣  
    discount = apply_discount(order_data)
    
    # 检查库存
    inventory_status = check_inventory(order_data)
    
    # 创建订单
    order_result = create_order(order_data, tax, discount)
    
    return order_result

# 一次性执行所有逻辑


态射的优势

🎯 组合性 - 像乐高一样任意组合
🛡️ 类型安全 - 编译时错误检测
📊 可观测性 - 每个步骤都可追踪
🔧 复用性 - 态射可在多个管道中复用
⚡ 性能 - 可能更高效（Go执行）
模板的优势

🚀 开发速度 - 快速实现复杂逻辑
🐍 灵活性 - 完整的Python表达能力
🔗 依赖管理 - 可以包含复杂依赖
📝 业务逻辑 - 适合实现完整业务流
🛡️ 安全 - 总是在沙箱中执行


如何选择

使用态射当：

需要数学保证的组合性
需要类型安全和编译时检查
需要详细的执行追踪
处理流程可以分解为独立步骤
性能是关键考量
使用模板当：

需要快速实现复杂业务逻辑
逻辑难以分解为独立步骤
需要完整的Python生态系统
开发速度比性能更重要
逻辑相对稳定，不需要频繁重组


最佳实践

混合使用模式

go
// 使用态射构建核心处理流程
corePipeline := system.Compose(
    DataValidationMorphism,
    DataTransformationMorphism, 
    BusinessLogicMorphism
)

// 在关键业务逻辑处使用模板
var BusinessLogicMorphism = Morphism{
    Process: func(obj Object) Object {
        // 调用业务逻辑模板
        return executeBusinessTemplate(obj, "advanced_calculation")
    },
}


总结

态射是数学抽象，关注组合性和类型安全
模板是工程实践，关注开发效率和灵活性
在您的代码执行器中：

态射用于构建可靠、可观测的处理管道
模板用于快速实现复杂的业务逻辑



态射完全可以封装沙箱的模板代码，这正是将两者的优势结合起来的最佳方式！



🚀 使用示例

1. 使用预定义沙箱态射

// 在系统初始化时注册预定义沙箱态射
sandboxSystem := category.NewSandboxCategorySystem(executor)
sandboxSystem.RegisterSandboxMorphismTemplates()

// 构建使用沙箱态射的管道
pipeline := sandboxSystem.Compose(
    sandboxSystem.GetMorphism("math_advanced_stats"),  // 沙箱态射
    sandboxSystem.GetMorphism("data_json_stringify"),  // 原有态射
)

// 执行管道 - 部分在沙箱中执行，部分在Go中执行
result := pipeline.Execute(input)


2. 动态创建沙箱态射

curl -X POST http://localhost:8080/api/v1/category/sandbox-morphisms/dynamic \
  -H "Content-Type: application/json" \
  -d '{
    "id": "custom_data_filter",
    "name": "custom_filter",
    "code": "def main(data):\n    numbers = data.get('numbers', [])\n    filtered = [x for x in numbers if x > data.get('threshold', 0)]\n    return {'filtered': filtered, 'count': len(filtered)}",
    "source_type": "number_array",
    "target_type": "filtered_data", 
    "description": "自定义数据过滤器",
    "timeout": 10
  }'

3. 混合执行管道

// 构建混合管道 - Go态射 + 沙箱态射
mixedPipeline := sandboxSystem.Compose(
    sandboxSystem.GetMorphism("data_json_parse"),      // Go态射
    sandboxSystem.GetMorphism("math_advanced_stats"),  // 沙箱态射
    sandboxSystem.GetMorphism("data_json_stringify"),  // Go态射
)

// 执行时自动处理执行环境切换
result := mixedPipeline.Execute(input)


沙箱态射的优势

1. 安全性与表达能力结合

// 安全：在沙箱中执行
// 表达：完整的Python能力
var APICallMorphism = CreateSandboxMorphism(SandboxMorphismConfig{
    Code: `
def main(data):
    import requests
    # 可以调用任意Python库
    response = requests.get("https://api.example.com/data")
    return response.json()
`,
})

2. 类型安全与动态性结合

// 类型安全：编译时类型检查
morphism.SourceType = "api_request"  // 输入类型
morphism.TargetType = "api_response" // 输出类型

// 动态性：运行时代码执行
// Python代码可以处理复杂的动态逻辑


// 组合性：数学保证的组合
pipeline := Compose(GoMorphism, SandboxMorphism, GoMorphism)

// 灵活性：沙箱态射可以包含复杂业务逻辑


// 组合性：数学保证的组合
pipeline := Compose(GoMorphism, SandboxMorphism, GoMorphism)

// 灵活性：沙箱态射可以包含复杂业务逻辑


 执行流程


输入 → [Go态射] → 中间结果 → [沙箱态射] → 中间结果 → [Go态射] → 输出
    ↓           ↓               ↓               ↓           ↓
 类型检查    类型检查       沙箱环境执行     类型检查    类型检查
              ↓                   ↓
            Go内存            安全隔离的
                            Python沙箱



 最佳实践场景

适合使用沙箱态射的情况：

复杂计算 - 需要Python数学库（numpy, pandas）
外部调用 - HTTP请求、数据库查询
文本处理 - 复杂的正则表达式、NLP
数据转换 - CSV/JSON解析、数据清洗
业务逻辑 - 复杂的条件判断和业务规则
适合使用Go态射的情况：

简单转换 - 基础数据类型转换
高性能 - 需要极致性能的简单操作
资源敏感 - 避免沙箱启动开销
类型严格 - 需要编译时类型安全
🏆 总结

沙箱态射 = 模板的灵活性 + 态射的组合性

通过将模板代码封装为态射，您获得了：

✅ 数学组合性 - 可以任意组合沙箱态射和Go态射
✅ 类型安全 - 编译时类型检查
✅ 沙箱安全 - 代码在隔离环境中执行
✅ 完整可观测性 - 每个步骤都有详细追踪
✅ Python表达能力 - 可以使用完整的Python生态系统
这确实是结合两者优势的最佳方案！



动态沙箱态射的使用方式

1. 在管道中组合使用

创建动态沙箱态射后，它可以像普通态射一样被组合到管道中：

# 1. 首先创建动态沙箱态射
curl -X POST http://localhost:8080/api/v1/category/sandbox-morphisms/dynamic \
  -H "Content-Type: application/json" \
  -d '{
    "id": "custom_filter",
    "name": "custom_filter", 
    "code": "def main(data):\n    numbers = data.get('numbers', [])\n    threshold = data.get('threshold', 10)\n    filtered = [x for x in numbers if x > threshold]\n    return {'filtered': filtered, 'count': len(filtered), 'threshold': threshold}",
    "source_type": "number_array",
    "target_type": "filtered_data",
    "description": "自定义数字过滤器",
    "timeout": 10
  }'


# 2. 创建使用该态射的管道
curl -X POST http://localhost:8080/api/v1/category/pipelines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "过滤分析管道",
    "description": "先过滤数据再进行分析",
    "morphism_ids": ["sandbox_custom_filter", "math_sum", "math_average"]
  }'

