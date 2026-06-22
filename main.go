package main

import (
	"AI_Visibility_Scanner/internal/ai/workflow"
	"AI_Visibility_Scanner/internal/config"
	scancontroller "AI_Visibility_Scanner/internal/controller/scan"
	"AI_Visibility_Scanner/utility/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 读取运行配置，组装扫描 workflow 和 HTTP controller。
	cfg := config.Load()
	scanner := workflow.NewScanner(cfg.WorkflowOptions())
	controller := scancontroller.NewV1WithWorkflow(scanner)

	// Gin 只负责 HTTP 编排，实际扫描逻辑在 internal/workflow。
	router := gin.New()
	router.Use(
		middleware.CORSMiddleware(), // 允许前端跨域调用 API。
		gin.Logger(),                // 输出基础访问日志。
		gin.Recovery(),              // 避免 panic 直接打崩服务。
	)
	scancontroller.RegisterRoutes(router, controller)
	log.Printf("AI Visibility Scanner 服务启动成功，监听地址：8080")
	log.Fatal(router.Run(":8080"))
}
