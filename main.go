package main

import (
	"log"

	"github.com/pengcunfu/go-mcp-redis/config"
	"github.com/pengcunfu/go-mcp-redis/handler"
	"github.com/pengcunfu/go-mcp-redis/tools"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 创建 Redis 处理器
	redisHandler := handler.NewRedisHandler(cfg)

	// 创建 MCP 服务器
	s := server.NewMCPServer(
		"go-mcp-redis",
		"1.0.0",
	)

	// 注册所有工具
	tools.RegisterTools(s, redisHandler)

	// 启动服务器
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("服务器错误: %v", err)
	}
}
