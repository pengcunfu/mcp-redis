package config

import (
	"flag"
	"fmt"
)

// Config 应用程序配置
type Config struct {
	Addr     string
	Password string
	DB       int
}

// LoadFromFlags 从命令行标志加载配置
func (c *Config) LoadFromFlags() {
	flag.StringVar(&c.Addr, "addr", "localhost:6379", "Redis 服务器地址")
	flag.StringVar(&c.Password, "password", "", "Redis 密码")
	flag.IntVar(&c.DB, "db", 0, "Redis 数据库编号")
	flag.Parse()
}

// Load 加载配置
func Load() *Config {
	cfg := &Config{}
	cfg.LoadFromFlags()
	return cfg
}

// String 返回配置的字符串表示
func (c *Config) String() string {
	return fmt.Sprintf("addr=%s, db=%d", c.Addr, c.DB)
}
