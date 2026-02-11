package redis

import (
	"context"
	"fmt"

	"github.com/pengcunfu/go-mcp-redis/config"
	"github.com/redis/go-redis/v9"
)

// Client Redis 客户端封装
type Client struct {
	client *redis.Client
	config *config.Config
}

// NewClient 创建 Redis 客户端
func NewClient(cfg *config.Config) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 测试连接
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("连接 Redis 失败: %v", err)
	}

	return &Client{
		client: rdb,
		config: cfg,
	}, nil
}

// GetClient 获取原生 Redis 客户端
func (c *Client) GetClient() *redis.Client {
	return c.client
}

// Close 关闭连接
func (c *Client) Close() error {
	return c.client.Close()
}
