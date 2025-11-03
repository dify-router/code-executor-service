// internal/models/route.go
package models

type Route struct {
    Path        string                 `json:"path"`
    Method      string                 `json:"method"`
    Code        string                 `json:"code"`
    Description string                 `json:"description"`
    Timeout     int                    `json:"timeout"`
    FunctionCall bool                  `json:"function_call"`
    CreatedAt   int64                  `json:"created_at"`
}

type RouteRequest struct {
    Path        string                 `json:"path"`
    Method      string                 `json:"method"`
    Code        string                 `json:"code"`
    Description string                 `json:"description"`
    Timeout     int                    `json:"timeout,omitempty"`
}

type RouteResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Message string      `json:"message,omitempty"`
}
