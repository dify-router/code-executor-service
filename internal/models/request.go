package models

import "time"

// TimeoutConfig 超时配置
type TimeoutConfig struct {
	Connect time.Duration `json:"connect"`
	Read    time.Duration `json:"read"`
	Write   time.Duration `json:"write"`
}

// HTTP 客户端相关模型
type HTTPConfig struct {
	Enabled       bool          `json:"enabled"`
	ConnectTimeout time.Duration `json:"connect_timeout"`
	ReadTimeout   time.Duration `json:"read_timeout"`
	WriteTimeout  time.Duration `json:"write_timeout"`
	SSLVerify     bool          `json:"ssl_verify"`
	MaxTextSize   int64         `json:"max_text_size"`
	MaxBinarySize int64         `json:"max_binary_size"`
}

type HTTPRequest struct {
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	Headers     map[string]string `json:"headers"`
	Body        []byte            `json:"body"`
	QueryParams map[string]string `json:"query_params,omitempty"`
}

type HTTPResponse struct {
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers"`
	Body       []byte            `json:"body"`
	Text       string            `json:"text"`
	Size       int64             `json:"size"`
}

// 沙箱相关模型
type CodeLanguage string

const (
	Python3 CodeLanguage = "python3"
)

type SandboxRequest struct {
	Language     string `json:"language"`
	Code         string `json:"code"`
	Preload      string `json:"preload"`
	EnableNetwork bool  `json:"enable_network"`
	Timeout      int    `json:"timeout"`
}

type SandboxResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Stdout string `json:"stdout"`
		Stderr string `json:"stderr"`
		Error  string `json:"error"`
	} `json:"data"`
}

type CodeExecutionRequest struct {
	Code         string                 `json:"code"`
	Inputs       map[string]interface{} `json:"inputs,omitempty"`
	Timeout      int                    `json:"timeout,omitempty"`
	FunctionCall bool                   `json:"function_call,omitempty"`
}

type CodeExecutionResponse struct {
	Success bool                   `json:"success"`
	Result  map[string]interface{} `json:"result,omitempty"`
	Output  string                 `json:"output,omitempty"`
	Error   string                 `json:"error,omitempty"`
}

type ExecutorConfig struct {
	Endpoint       string        `json:"endpoint"`
	APIKey         string        `json:"api_key"`
	ConnectTimeout time.Duration `json:"connect_timeout"`
	ReadTimeout    time.Duration `json:"read_timeout"`
	WriteTimeout   time.Duration `json:"write_timeout"`
	EnableNetwork  bool          `json:"enable_network"`
	MaxRetries     int           `json:"max_retries"`
}

// HTTP 客户端配置
type Config struct {
	BaseURL    string         `json:"base_url"`
	Timeout    *TimeoutConfig `json:"timeout"`
	SSLVerify  bool           `json:"ssl_verify"`
	MaxRetries int            `json:"max_retries"`
}

type Request struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    []byte            `json:"body"`
}

type Response struct {
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers"`
	Body       []byte            `json:"body"`
	Text       string            `json:"text"`
	Size       int64             `json:"size"`
}
