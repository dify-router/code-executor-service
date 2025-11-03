// internal/executor/sandbox_executor.go
package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"code-executor-service/internal/models"
	"code-executor-service/pkg/httpclient"
)

// CodeExecutor 代码执行器
type CodeExecutor struct {
	config     *models.ExecutorConfig
	httpClient *httpclient.Client
	transformer TemplateTransformer
}

// NewCodeExecutor 创建代码执行器
func NewCodeExecutor(config *models.ExecutorConfig) *CodeExecutor {
	// 创建HTTP客户端
	httpConfig := &httpclient.Config{
		BaseURL: config.Endpoint,
		Timeout: &models.TimeoutConfig{
			Connect: config.ConnectTimeout,
			Read:    config.ReadTimeout,
			Write:   config.WriteTimeout,
		},
		SSLVerify:  true,
		MaxRetries: config.MaxRetries,
	}

	client, err := httpclient.NewClient(httpConfig)
	if err != nil {
		log.Printf("Warning: Failed to create HTTP client: %v", err)
		// 继续创建执行器，但HTTP客户端可能不可用
	}

	return &CodeExecutor{
		config:     config,
		httpClient: client,
		transformer: NewPython3Transformer(),
	}
}

// ExecuteCode 执行代码
func (e *CodeExecutor) ExecuteCode(ctx context.Context, request *models.SandboxRequest) (*models.SandboxResponse, error) {
	if e.httpClient == nil {
		return nil, fmt.Errorf("HTTP client not initialized")
	}

	// 准备请求头
	headers := map[string]string{
		"X-Api-Key":      e.config.APIKey,
		"Content-Type":   "application/json",
	}

	// 序列化请求体
	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	// 发送请求
	httpRequest := &httpclient.Request{
		Method:  "POST",
		URL:     e.config.Endpoint,
		Headers: headers,
		Body:    body,
	}

	response, err := e.httpClient.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %v", err)
	}

	// 解析响应
	var sandboxResponse models.SandboxResponse
	if err := json.Unmarshal(response.Body, &sandboxResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return &sandboxResponse, nil
}


// ExecuteSimpleCode 执行简单代码
func (e *CodeExecutor) ExecuteSimpleCode(ctx context.Context, code string, timeout int) (string, error) {
	sandboxRequest := &models.SandboxRequest{
		Language:     "python3",
		Code:         code,
		Preload:      "",
		EnableNetwork: e.config.EnableNetwork,
		Timeout:      timeout,
	}

	response, err := e.ExecuteCode(ctx, sandboxRequest)
	if err != nil {
		return "", err
	}

	if response.Code != 0 {
		return "", fmt.Errorf("sandbox error %d: %s", response.Code, response.Message)
	}

	if response.Data.Error != "" {
		return "", fmt.Errorf("execution error: %s", response.Data.Error)
	}

	return response.Data.Stdout, nil
}

// TestConnection 测试连接
func (e *CodeExecutor) TestConnection(ctx context.Context) bool {
	_, err := e.ExecuteSimpleCode(ctx, `print("Connection test")`, 5)
	return err == nil
}

func (e *CodeExecutor) ExecuteFunction(ctx context.Context, code string, inputs map[string]interface{}, timeout int) (map[string]interface{}, error) {
	// 转换代码模板
	runnerScript, preloadScript := e.transformer.Transform(code, inputs)

	// 创建沙箱请求
	sandboxRequest := &models.SandboxRequest{
		Language:     "python3",
		Code:         runnerScript,
		Preload:      preloadScript,
		EnableNetwork: e.config.EnableNetwork,
		Timeout:      timeout,
	}

	// 执行代码
	response, err := e.ExecuteCode(ctx, sandboxRequest)
	if err != nil {
		return nil, err
	}

	// 检查错误
	if response.Code != 0 {
		return nil, fmt.Errorf("sandbox error %d: %s", response.Code, response.Message)
	}

	if response.Data.Error != "" {
		return nil, fmt.Errorf("execution error: %s", response.Data.Error)
	}

	// 调试：输出原始响应
	fmt.Printf("   [DEBUG] 原始输出: %s\n", response.Data.Stdout)

	// 提取结果
	result, err := e.transformer.ExtractResult(response.Data.Stdout)
	if err != nil {
		return nil, fmt.Errorf("failed to extract result: %v", err)
	}

	return result, nil
}
