go build -o bin/server ./cmd/server

./bin/server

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



