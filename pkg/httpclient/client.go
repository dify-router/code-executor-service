package httpclient

import (
	"bytes"
	"crypto/tls"
	"io"
	"net/http"
	"time"

	"code-executor-service/internal/models"
)

type Client struct {
	client *http.Client
	config *Config
}

type Config struct {
	BaseURL    string
	Timeout    *models.TimeoutConfig
	SSLVerify  bool
	MaxRetries int
}

type Request struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    []byte
}

func NewClient(cfg *Config) (*Client, error) {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: !cfg.SSLVerify,
		},
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     30 * time.Second,
	}

	// 计算总超时时间
	totalTimeout := time.Duration(0)
	if cfg.Timeout != nil {
		totalTimeout = cfg.Timeout.Connect + cfg.Timeout.Read + cfg.Timeout.Write
	} else {
		// 默认超时
		totalTimeout = 120 * time.Second
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   totalTimeout,
	}

	return &Client{
		client: client,
		config: cfg,
	}, nil
}

func (c *Client) Do(req *Request) (*models.Response, error) {
	httpReq, err := http.NewRequest(req.Method, req.URL, bytes.NewReader(req.Body))
	if err != nil {
		return nil, err
	}

	// 设置请求头
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	return c.createResponse(httpResp)
}

func (c *Client) createResponse(resp *http.Response) (*models.Response, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	headers := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	return &models.Response{
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       body,
		Text:       string(body),
		Size:       int64(len(body)),
	}, nil
}
