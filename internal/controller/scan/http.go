package scan

import (
	"net/http"

	"AI_Visibility_Scanner/api/scan/v1"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, controller *ControllerV1) {
	// 对外只暴露健康检查和完整扫描接口。
	api := router.Group("/api")
	api.GET("/health", healthHandler)
	api.POST("/scan", controller.handleScan)
}

func healthHandler(c *gin.Context) {
	// 健康检查，不触发扫描。
	writeOK(c, gin.H{"status": "ok"})
}

func (c *ControllerV1) handleScan(ctx *gin.Context) {
	// 完整扫描入口。
	var req v1.ScanReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		writeError(ctx, http.StatusBadRequest, err.Error())
		return
	}
	res, err := c.Scan(ctx.Request.Context(), &req)
	if err != nil {
		writeError(ctx, http.StatusBadRequest, err.Error())
		return
	}
	writeOK(ctx, res)
}

func writeOK(c *gin.Context, data any) {
	// 统一成功响应格式。
	c.JSON(http.StatusOK, gin.H{
		"message": "200",
		"data":    data,
	})
}

func writeError(c *gin.Context, status int, message string) {
	// 统一错误响应格式。
	c.JSON(status, gin.H{
		"message": message,
		"data":    nil,
	})
}
