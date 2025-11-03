package middleware

import (
	"net/http"

	"code-executor-service/pkg/response"
)

func APIKeyAuth(validKeys []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 跳过健康检查
			if r.URL.Path == "/health" || r.URL.Path == "/ready" || r.URL.Path == "/api/v1/health" {
				next.ServeHTTP(w, r)
				return
			}

			// 获取 API Key
			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				apiKey = r.URL.Query().Get("api_key")
			}

			// 验证 API Key
			valid := false
			for _, key := range validKeys {
				if key == apiKey {
					valid = true
					break
				}
			}

			if !valid {
				response.Error(w, http.StatusUnauthorized, "无效的 API Key")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
