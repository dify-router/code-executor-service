// cmd/server/main.go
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
	apimiddleware "code-executor-service/internal/api/middleware"
	"code-executor-service/internal/config"
	"code-executor-service/internal/service"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	// 加载配置
	cfg := config.DefaultConfig()

	// 创建服务 - 使用范畴论版本
	executorService, err := service.NewCategoryExecutorService(cfg)
	if err != nil {
		log.Fatalf("Failed to create executor service: %v", err)
	}


	// 创建服务 - 使用沙箱范畴版本
	sandboxCategoryService, err := service.NewSandboxCategoryService(cfg)
	if err != nil {
		log.Fatalf("Failed to create sandbox category service: %v", err)
	}



	// 创建处理器 - 所有处理器都使用 CategoryExecutorService
	executeHandler := handlers.NewExecuteHandler(executorService)
	healthHandler := handlers.NewHealthHandler(executorService)
	templatesHandler := handlers.NewTemplatesHandler(executorService)
	routesHandler := handlers.NewRoutesHandler(executorService)
	categoryHandler := handlers.NewCategoryHandler(executorService)

    sandboxCategoryHandler := handlers.NewSandboxCategoryHandler(sandboxCategoryService) // 新增

	// 创建路由
	r := chi.NewRouter()

	// 中间件
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(60 * time.Second))
	
	if cfg.Server.EnableCORS {
		r.Use(apimiddleware.CORS)
	}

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
			r.Post("/", routesHandler.RegisterRoute)
			r.Get("/", routesHandler.ListRoutes)
			r.Delete("/{method}/{path}", routesHandler.DeleteRoute)
			r.Post("/execute", routesHandler.ExecuteRouteAPI)
		})

		// 🎯 新增：范畴论管道管理
		r.Route("/category", func(r chi.Router) {
			r.Post("/pipelines", categoryHandler.CreatePipeline)
			//r.Post("/pipelines/execute", categoryHandler.ExecutePipeline)
            r.Post("/pipelines/execute/sandbox", sandboxCategoryHandler.ExecutePipelineSandbox)
		    r.Post("/pipelines/execute/normal", sandboxCategoryHandler.ExecutePipelineNormal)
			r.Get("/pipelines", categoryHandler.ListPipelines)
			r.Get("/morphisms", categoryHandler.ListMorphisms)
			r.Post("/pipelines/compose", categoryHandler.ComposePipelines)
           	r.Post("/sandbox-morphisms", sandboxCategoryHandler.RegisterSandboxMorphism)
		    r.Post("/sandbox-morphisms/dynamic", sandboxCategoryHandler.CreateDynamicSandboxMorphism) // 新增
		})
	})

	// 动态路由处理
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
		log.Printf("🚀 范畴论代码执行器服务启动在 http://localhost:%d", cfg.Server.Port)
		log.Printf("📚 API 文档: http://localhost:%d/api/v1/health", cfg.Server.Port)
		log.Printf("🎯 范畴论特性:")
		log.Printf("   - 数学保证的组合性")
		log.Printf("   - 类型安全的执行流程") 
		log.Printf("   - 可组合的处理管道")
		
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
