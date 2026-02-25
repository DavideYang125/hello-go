package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"hello-go/internal/handler"
	"hello-go/internal/service"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "hello-go/docs" // Swagger 自动生成的文档
)

// @title           并发任务管理服务 API
// @version         1.0
// @description     这是一个展示 Go 并发特性的 REST API 服务，实现了任务的并发执行、状态管理和进度监控。
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.example.com/support
// @contact.email  support@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api

// @tag.name     任务管理
// @tag.description 任务的创建、查询、取消等操作

func main() {
	// 设置 Gin 模式（从环境变量读取，默认 debug）
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建任务服务
	// maxWorkers = 5 表示最多同时运行 5 个任务
	// 类似 .NET 的线程池大小限制
	taskService := service.NewTaskService(5)

	// 创建 HTTP 处理器
	taskHandler := handler.NewTaskHandler(taskService)

	// 创建 Gin 路由
	r := gin.Default()

	// 注册中间件
	r.Use(corsMiddleware())
	r.Use(loggerMiddleware())

	// 注册路由
	setupRoutes(r, taskHandler)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// 在 goroutine 中启动服务器
	go func() {
		log.Println("🚀 Task Management Server starting on :8080")
		log.Println("📖 Swagger UI: http://localhost:8080/swagger/index.html")
		log.Println("📝 API Documentation:")
		log.Println("   POST   /api/tasks              - Create task")
		log.Println("   POST   /api/tasks/batch        - Create batch tasks")
		log.Println("   POST   /api/tasks/quick/:count - Quick create tasks")
		log.Println("   GET    /api/tasks              - Get all tasks")
		log.Println("   GET    /api/tasks/:id          - Get task by ID")
		log.Println("   GET    /api/tasks/stats/summary - Get statistics")
		log.Println("   DELETE /api/tasks/:id          - Cancel task")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待服务器启动
	time.Sleep(500 * time.Millisecond)

	// 自动打开浏览器
	openBrowser("http://localhost:8080/swagger/index.html")

	// 优雅关闭（处理 Ctrl+C 信号）
	// 类似 .NET 的 IHostApplicationLifetime
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	// 设置关闭超时
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 关闭任务服务（等待运行中的任务完成）
	taskService.Shutdown(5 * time.Second)

	// 关闭 HTTP 服务器
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("✅ Server exited gracefully")
}

// setupRoutes 配置路由
func setupRoutes(r *gin.Engine, taskHandler *handler.TaskHandler) {
	// Swagger UI 文档路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 业务 API 路由
	api := r.Group("/api")
	{
		tasks := api.Group("/tasks")
		{
			tasks.POST("", taskHandler.CreateTask)              // 创建单个任务
			tasks.POST("/batch", taskHandler.CreateBatchTasks)  // 批量创建任务
			tasks.POST("/quick/:count", taskHandler.CreateQuickTasks) // 快速创建测试任务
			tasks.GET("", taskHandler.GetAllTasks)              // 获取所有任务
			tasks.GET("/stats/summary", taskHandler.GetStats)   // 获取统计信息
			tasks.GET("/:id", taskHandler.GetTask)              // 获取任务详情
			tasks.DELETE("/:id", taskHandler.CancelTask)        // 取消任务
		}
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})
}

// openBrowser 自动打开浏览器
// 支持 Windows、macOS 和 Linux
func openBrowser(url string) {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start"}
	case "darwin":
		cmd = "open"
	case "linux":
		cmd = "xdg-open"
	default:
		log.Printf("Unsupported OS: %s", runtime.GOOS)
		return
	}

	args = append(args, url)
	if err := exec.Command(cmd, args...).Start(); err != nil {
		log.Printf("Failed to open browser: %v", err)
	}
}

// corsMiddleware CORS 中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// loggerMiddleware 自定义日志中间件
func loggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 记录日志
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		log.Printf("[GIN] %s | %3d | %13v | %15s | %-7s %s",
			time.Now().Format("2006/01/02 - 15:04:05"),
			statusCode,
			latency,
			clientIP,
			method,
			path,
		)
	}
}
