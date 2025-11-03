package models

// CodeTemplates 代码模板集合
type CodeTemplates struct{}

// MathCalculator 数学计算器模板
func (t *CodeTemplates) MathCalculator() string {
	return `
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
`
}

// DataAnalyzer 数据分析器模板
func (t *CodeTemplates) DataAnalyzer() string {
	return `
def main(dataset: dict):
    import json, math
    data = dataset.get("data", [])
    analysis_type = dataset.get("analysis_type", "basic")
    results = {"data_count": len(data), "analysis_type": analysis_type}
    if data:
        if analysis_type == "basic":
            results.update({"sum": sum(data), "mean": sum(data) / len(data), "max": max(data), "min": min(data)})
        elif analysis_type == "statistical":
            mean = sum(data) / len(data)
            variance = sum((x - mean) ** 2 for x in data) / len(data)
            results.update({"mean": mean, "variance": variance, "std_dev": math.sqrt(variance), "range": max(data) - min(data)})
    return results
`
}

// OrderAnalyzer 订单分析器模板
func (t *CodeTemplates) OrderAnalyzer() string {
	return `
def main(orders: list, date_filter: str = None, min_amount: float = 0):
    import json
    filtered_orders = []
    total_revenue = 0
    for order in orders:
        amount = order.get("amount", 0)
        if amount >= min_amount:
            order_date = order.get("date", "")
            if not date_filter or order_date >= date_filter:
                filtered_orders.append(order)
                total_revenue += amount
    avg_order_value = total_revenue / len(filtered_orders) if filtered_orders else 0
    return {
        "total_orders": len(orders),
        "filtered_orders": len(filtered_orders),
        "total_revenue": round(total_revenue, 2),
        "average_order_value": round(avg_order_value, 2),
        "filter_criteria": {"date_filter": date_filter, "min_amount": min_amount}
    }
`
}
