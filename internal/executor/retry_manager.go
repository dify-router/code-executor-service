// internal/executor/retry_manager.go
package executor

import (
	"context"
	"time"
)

// RetryManager 重试管理器
type RetryManager struct {
	config      *RetryConfig
	currentTry  int
}

// RetryConfig 重试配置
type RetryConfig struct {
	Enabled      bool    `json:"enabled"`
	MaxRetries   int     `json:"max_retries"`
	BaseInterval float64 `json:"base_interval"`
}

func NewRetryManager(config *RetryConfig) *RetryManager {
	if config == nil {
		config = &RetryConfig{
			Enabled:      true,
			MaxRetries:   3,
			BaseInterval: 1.0,
		}
	}
	return &RetryManager{
		config: config,
	}
}

func (r *RetryManager) DoWithRetry(ctx context.Context, fn func() error) error {
	for {
		err := fn()
		if err == nil {
			return nil
		}

		if !r.shouldRetry(err) {
			return err
		}

		r.currentTry++
		if r.currentTry > r.config.MaxRetries {
			return err
		}

		// 等待下一次重试
		backoffFactor := 1 << (r.currentTry - 1) // 这是整数运算
		waitTime := time.Duration(float64(backoffFactor) * r.config.BaseInterval * float64(time.Second))
		
		select {
		case <-time.After(waitTime):
			continue
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (r *RetryManager) shouldRetry(err error) bool {
	if !r.config.Enabled {
		return false
	}

	if r.currentTry >= r.config.MaxRetries {
		return false
	}

	// 根据错误类型决定是否重试
	// 这里可以添加更复杂的重试逻辑，比如只对网络错误重试
	return true
}
