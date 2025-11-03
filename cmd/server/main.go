package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"code-executor-service/internal/api/handlers"
	apimiddleware "code-executor-service/internal/api/middleware" // 使用别名避免冲突
	"code-executor-service/internal/config"
	"code-executor-service/internal/service"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware" // 使用别名
)

func main() {
	// 加载配置
	cfg := config.DefaultConfig()

	// 创建服务
	executorService, err := service.NewExecutorService(cfg)
	if err != nil {
		log.Fatalf("Failed to create executor service: %v", err)
	}

	// 创建处理器
	executeHandler := handlers.NewExecuteHandler(executorService)
	healthHandler := handlers.NewHealthHandler(executorService)
	templatesHandler := handlers.NewTemplatesHandler(executorService)
	routesHandler := handlers.NewRoutesHandler(executorService) // 新增

	// 创建路由
	r := chi.NewRouter()

	// 中间件 - 使用正确的包名
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(60 * time.Second))
	
	if cfg.Server.EnableCORS {
		r.Use(apimiddleware.CORS) // 使用我们自定义的 CORS 中间件
	}
	
    //if len(cfg.Security.APIKeys) > 0 {
	//	r.Use(apimiddleware.APIKeyAuth(cfg.Security.APIKeys)) // 使用我们自定义的认证中间件
	//}

	// 路由定义
r.Route("/api/v1", func(r chi.Router) {
    // 健康检查
    r.Get("/health", healthHandler.HealthCheck)
    r.Get("/ready", healthHandler.ReadyCheck)

    // 代码执行
    r.Post("/execute", executeHandler.ExecuteCode)
    r.Post("/execute/template/{template}", executeHandler.ExecuteTemplate)

    // 模板管理
    r.Get("/templates", templatesHandler.ListTemplates)
    r.Get("/templates/{name}", templatesHandler.GetTemplate)

    // 路由管理
    r.Route("/routes", func(r chi.Router) {
        r.Post("/", routesHandler.RegisterRoute)    // 注册路由
        r.Get("/", routesHandler.ListRoutes)        // 列出路由
        r.Delete("/{method}/{path}", routesHandler.DeleteRoute) // 删除路由
        r.Post("/execute", routesHandler.ExecuteRouteAPI) // 新增：通过API执行路由
    })
})
	// 动态路由处理 - 这需要放在最后，使用 HandleFunc
	r.HandleFunc("/api/*", routesHandler.ExecuteRoute)

	// 静态文件服务
	r.Handle("/*", http.FileServer(http.Dir("./static")))

	// 启动服务器
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// 优雅关闭
	go func() {
		log.Printf("🚀 代码执行器服务启动在 http://localhost:%d", cfg.Server.Port)
		log.Printf("📚 API 文档: http://localhost:%d/api/v1/health", cfg.Server.Port)
		
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在关闭服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("服务器关闭失败: %v", err)
	}

	log.Println("服务器已关闭")
}
