# MCP Redis Server

一个 Model Context Protocol (MCP) 服务器，让 AI 能够操作 Redis 数据库。

## 功能特性

支持完整的 Redis 操作：

- **基础操作**: PING, SET, GET, DEL, EXISTS, KEYS, TYPE, TTL, EXPIRE
- **数字操作**: INCR, DECR
- **哈希操作**: HSET, HGET, HGETALL, HDEL
- **列表操作**: LPUSH, RPUSH, LRANGE, LLEN, LPOP, RPOP
- **集合操作**: SADD, SMEMBERS, SISMEMBER, SREM
- **有序集合操作**: ZADD, ZRANGE, ZREM
- **服务器操作**: DBSIZE, FLUSHDB, INFO

## 安装

### 从源码构建

```bash
# 克隆仓库
git clone https://github.com/pengcunfu/go-mcp-redis.git
cd go-mcp-redis

# 下载依赖
go mod download

# 构建可执行文件
go build -o mcp-redis
```

### 使用 Go 安装

```bash
go install github.com/pengcunfu/go-mcp-redis@latest
```

## 配置

### 命令行参数

```bash
mcp-redis [选项]

选项:
  -addr string
        Redis 服务器地址 (默认 "localhost:6379")
  -password string
        Redis 密码 (默认 "")
  -db int
        Redis 数据库编号 (默认 0)
```

### 使用示例

```bash
# 连接到本地 Redis，使用数据库 0
mcp-redis

# 连接到远程 Redis
mcp-redis -addr redis.example.com:6379 -password mypassword -db 1
```

## MCP 配置

在 Claude Desktop 或其他支持 MCP 的应用中添加此服务器：

### 配置示例 (Claude Desktop)

编辑配置文件 `claude_desktop_config.json`:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
**Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "redis": {
      "command": "/path/to/mcp-redis",
      "args": ["-addr", "localhost:6379", "-password", "", "-db", "0"]
    }
  }
}
```

## 支持的工具

### 基础操作

| 工具 | 描述 |
|------|------|
| `ping` | 测试与 Redis 服务器的连接 |
| `set` | 设置键值对，可设置过期时间 |
| `get` | 获取键的值 |
| `del` | 删除一个或多个键 |
| `exists` |检查一个或多个键是否存在 |
| `keys` | 查找所有匹配给定模式的键 |
| `type` | 获取键的类型 |
| `ttl` | 获取键的剩余过期时间 |
| `expire` | 设置键的过期时间 |

### 数字操作

| 工具 | 描述 |
|------|------|
| `incr` | 将键中存储的数字值加一 |
| `decr` | 将键中存储的数字值减一 |

### 哈希操作

| 工具 | 描述 |
|------|------|
| `hset` | 设置哈希表中的字段值 |
| `hget` | 获取哈希表中指定字段的值 |
| `hgetall` | 获取哈希表中所有字段和值 |
| `hdel` | 删除哈希表中的一个或多个字段 |

### 列表操作

| 工具 | 描述 |
|------|------|
| `lpush` | 将一个或多个值插入到列表头部 |
| `rpush` | 将一个或多个值插入到列表尾部 |
| `lrange` | 获取列表指定范围内的元素 |
| `llen` | 获取列表长度 |
| `lpop` | 移出并获取列表头部元素 |
| `rpop` | 移出并获取列表尾部元素 |

### 集合操作

| 工具 | 描述 |
|------|------|
| `sadd` | 向集合添加一个或多个成员 |
| `smembers` | 获取集合中的所有成员 |
| `sismember` | 判断成员是否是集合的成员 |
| `srem` | 移除集合中一个或多个成员 |

### 有序集合操作

| 工具 | 描述 |
|------|------|
| `zadd` | 向有序集合添加成员或更新分数 |
| `zrange` | 返回有序集合指定区间的成员 |
| `zrem` | 移除有序集合中的成员 |

### 服务器操作

| 工具 | 描述 |
|------|------|
| `dbsize` | 返回当前数据库的键数量 |
| `flushdb` | 清空当前数据库（危险操作） |
| `info` | 获取 Redis 服务器信息和统计 |

## 使用示例

### 与 AI 对话示例

```
用户: 请连接 Redis 并设置一个键值对
AI: 我来帮你设置。你想设置什么键名和值？

用户: 键名是 "user:1001"，值是 "Alice"
AI: [调用 set 工具]
已成功设置键 user:1001

用户: 查看这个键的值
AI: [调用 get 工具]
user:1001 的值是 "Alice"

用户: 设置这个键 10 秒后过期
AI: [调用 expire 工具]
已成功设置键 user:1001 的过期时间为 10 秒
```

## 许可证

MIT License
