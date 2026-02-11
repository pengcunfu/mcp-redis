package handler

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/pengcunfu/go-mcp-redis/config"
	"github.com/pengcunfu/go-mcp-redis/redis"
	redisv9 "github.com/redis/go-redis/v9"
)

// RedisHandler Redis 操作处理器
type RedisHandler struct {
	client *redis.Client
	config *config.Config
}

// NewRedisHandler 创建 Redis 处理器
func NewRedisHandler(cfg *config.Config) *RedisHandler {
	client, err := redis.NewClient(cfg)
	if err != nil {
		panic(fmt.Sprintf("创建 Redis 客户端失败: %v", err))
	}
	return &RedisHandler{
		client: client,
		config: cfg,
	}
}

// HandleSet 设置键值
func (h *RedisHandler) HandleSet(key string, value interface{}, expiration int) (string, error) {
	ctx := context.Background()
	var dur time.Duration
	if expiration > 0 {
		dur = time.Duration(expiration) * time.Second
	}

	err := h.client.GetClient().Set(ctx, key, value, dur).Err()
	if err != nil {
		return "", err
	}

	msg := fmt.Sprintf("成功设置键 %s", key)
	if expiration > 0 {
		msg += fmt.Sprintf(", 过期时间: %d 秒", expiration)
	}
	return msg, nil
}

// HandleGet 获取键值
func (h *RedisHandler) HandleGet(key string) (string, error) {
	ctx := context.Background()
	val, err := h.client.GetClient().Get(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return val, nil
}

// HandleDel 删除键
func (h *RedisHandler) HandleDel(keys []string) (string, error) {
	ctx := context.Background()
	result, err := h.client.GetClient().Del(ctx, keys...).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("成功删除 %d 个键", result), nil
}

// HandleExists 检查键是否存在
func (h *RedisHandler) HandleExists(keys []string) (string, error) {
	ctx := context.Background()
	count, err := h.client.GetClient().Exists(ctx, keys...).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d 个键存在", count), nil
}

// HandleKeys 获取所有匹配的键
func (h *RedisHandler) HandleKeys(pattern string) (string, error) {
	ctx := context.Background()
	keys, err := h.client.GetClient().Keys(ctx, pattern).Result()
	if err != nil {
		return "", err
	}
	if len(keys) == 0 {
		return "未找到匹配的键", nil
	}
	result := ""
	for _, key := range keys {
		result += key + "\n"
	}
	return result, nil
}

// HandleTTL 获取键的过期时间
func (h *RedisHandler) HandleTTL(key string) (string, error) {
	ctx := context.Background()
	ttl, err := h.client.GetClient().TTL(ctx, key).Result()
	if err != nil {
		return "", err
	}
	if ttl == -2*time.Second {
		return fmt.Sprintf("键 %s 不存在", key), nil
	} else if ttl == -1*time.Second {
		return fmt.Sprintf("键 %s 没有设置过期时间", key), nil
	}
	return fmt.Sprintf("键 %s 的过期时间: %v", key, ttl), nil
}

// HandleExpire 设置键的过期时间
func (h *RedisHandler) HandleExpire(key string, seconds int) (string, error) {
	ctx := context.Background()
	result, err := h.client.GetClient().Expire(ctx, key, time.Duration(seconds)*time.Second).Result()
	if err != nil {
		return "", err
	}
	if result {
		return fmt.Sprintf("成功设置键 %s 的过期时间为 %d 秒", key, seconds), nil
	}
	return fmt.Sprintf("键 %s 不存在", key), nil
}

// HandleType 获取键的类型
func (h *RedisHandler) HandleType(key string) (string, error) {
	ctx := context.Background()
	keyType, err := h.client.GetClient().Type(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("键 %s 的类型: %s", key, keyType), nil
}

// HandleIncr 原子递增
func (h *RedisHandler) HandleIncr(key string) (string, error) {
	ctx := context.Background()
	val, err := h.client.GetClient().Incr(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("成功递增, 当前值: %d", val), nil
}

// HandleDecr 原子递减
func (h *RedisHandler) HandleDecr(key string) (string, error) {
	ctx := context.Background()
	val, err := h.client.GetClient().Decr(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("成功递减, 当前值: %d", val), nil
}

// HandleHSet 设置哈希字段
func (h *RedisHandler) HandleHSet(key, field, value string) (string, error) {
	ctx := context.Background()
	result, err := h.client.GetClient().HSet(ctx, key, field, value).Result()
	if err != nil {
		return "", err
	}
	if result == 0 {
		return fmt.Sprintf("更新哈希字段 %s.%s", key, field), nil
	}
	return fmt.Sprintf("创建哈希字段 %s.%s", key, field), nil
}

// HandleHGet 获取哈希字段
func (h *RedisHandler) HandleHGet(key, field string) (string, error) {
	ctx := context.Background()
	val, err := h.client.GetClient().HGet(ctx, key, field).Result()
	if err != nil {
		return "", err
	}
	return val, nil
}

// HandleHGetAll 获取哈希所有字段
func (h *RedisHandler) HandleHGetAll(key string) (string, error) {
	ctx := context.Background()
	val, err := h.client.GetClient().HGetAll(ctx, key).Result()
	if err != nil {
		return "", err
	}
	if len(val) == 0 {
		return fmt.Sprintf("哈希 %s 为空或不存在", key), nil
	}
	result := fmt.Sprintf("哈希 %s:\n", key)
	for k, v := range val {
		result += fmt.Sprintf("  %s: %s\n", k, v)
	}
	return result, nil
}

// HandleHDel 删除哈希字段
func (h *RedisHandler) HandleHDel(key string, fields []string) (string, error) {
	ctx := context.Background()
	result, err := h.client.GetClient().HDel(ctx, key, fields...).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("成功删除 %d 个哈希字段", result), nil
}

// HandleLPush 列表左推
func (h *RedisHandler) HandleLPush(key string, values []string) (string, error) {
	ctx := context.Background()
	// 将 []string 转换为 []interface{}
	interfaceValues := make([]interface{}, len(values))
	for i, v := range values {
		interfaceValues[i] = v
	}
	length, err := h.client.GetClient().LPush(ctx, key, interfaceValues...).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("成功向列表 %s 左侧添加元素, 当前列表长度: %d", key, length), nil
}

// HandleRPush 列表右推
func (h *RedisHandler) HandleRPush(key string, values []string) (string, error) {
	ctx := context.Background()
	interfaceValues := make([]interface{}, len(values))
	for i, v := range values {
		interfaceValues[i] = v
	}
	length, err := h.client.GetClient().RPush(ctx, key, interfaceValues...).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("成功向列表 %s 右侧添加元素, 当前列表长度: %d", key, length), nil
}

// HandleLRange 获取列表范围
func (h *RedisHandler) HandleLRange(key string, start, stop int) (string, error) {
	ctx := context.Background()
	val, err := h.client.GetClient().LRange(ctx, key, int64(start), int64(stop)).Result()
	if err != nil {
		return "", err
	}
	if len(val) == 0 {
		return fmt.Sprintf("列表 %s 为空或索引超出范围", key), nil
	}
	result := fmt.Sprintf("列表 %s:\n", key)
	for i, v := range val {
		result += fmt.Sprintf("  %d: %s\n", start+i, v)
	}
	return result, nil
}

// HandleLLen 获取列表长度
func (h *RedisHandler) HandleLLen(key string) (string, error) {
	ctx := context.Background()
	length, err := h.client.GetClient().LLen(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("列表 %s 的长度: %d", key, length), nil
}

// HandleLPop 列表左弹
func (h *RedisHandler) HandleLPop(key string) (string, error) {
	ctx := context.Background()
	val, err := h.client.GetClient().LPop(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("从列表 %s 左侧弹出: %s", key, val), nil
}

// HandleRPop 列表右弹
func (h *RedisHandler) HandleRPop(key string) (string, error) {
	ctx := context.Background()
	val, err := h.client.GetClient().RPop(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("从列表 %s 右侧弹出: %s", key, val), nil
}

// HandleSAdd 集合添加
func (h *RedisHandler) HandleSAdd(key string, members []string) (string, error) {
	ctx := context.Background()
	interfaceMembers := make([]interface{}, len(members))
	for i, v := range members {
		interfaceMembers[i] = v
	}
	count, err := h.client.GetClient().SAdd(ctx, key, interfaceMembers...).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("成功向集合 %s 添加 %d 个新成员", key, count), nil
}

// HandleSMembers 获取集合所有成员
func (h *RedisHandler) HandleSMembers(key string) (string, error) {
	ctx := context.Background()
	members, err := h.client.GetClient().SMembers(ctx, key).Result()
	if err != nil {
		return "", err
	}
	if len(members) == 0 {
		return fmt.Sprintf("集合 %s 为空或不存在", key), nil
	}
	result := fmt.Sprintf("集合 %s (%d 个成员):\n", key, len(members))
	for _, member := range members {
		result += fmt.Sprintf("  - %s\n", member)
	}
	return result, nil
}

// HandleSIsMember 检查是否是集合成员
func (h *RedisHandler) HandleSIsMember(key, member string) (string, error) {
	ctx := context.Background()
	isMember, err := h.client.GetClient().SIsMember(ctx, key, member).Result()
	if err != nil {
		return "", err
	}
	if isMember {
		return fmt.Sprintf("'%s' 是集合 %s 的成员", member, key), nil
	}
	return fmt.Sprintf("'%s' 不是集合 %s 的成员", member, key), nil
}

// HandleSRem 集合删除
func (h *RedisHandler) HandleSRem(key string, members []string) (string, error) {
	ctx := context.Background()
	interfaceMembers := make([]interface{}, len(members))
	for i, v := range members {
		interfaceMembers[i] = v
	}
	count, err := h.client.GetClient().SRem(ctx, key, interfaceMembers...).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("从集合 %s 删除 %d 个成员", key, count), nil
}

// HandleZAdd 有序集合添加
func (h *RedisHandler) HandleZAdd(key string, members map[string]float64) (string, error) {
	ctx := context.Background()
	var zs []redisv9.Z
	for member, score := range members {
		zs = append(zs, redisv9.Z{Score: score, Member: member})
	}
	count, err := h.client.GetClient().ZAdd(ctx, key, zs...).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("成功向有序集合 %s 添加/更新 %d 个成员", key, count), nil
}

// HandleZRange 获取有序集合范围
func (h *RedisHandler) HandleZRange(key string, start, stop int, withScores bool) (string, error) {
	ctx := context.Background()
	var result string
	if withScores {
		val, err := h.client.GetClient().ZRangeWithScores(ctx, key, int64(start), int64(stop)).Result()
		if err != nil {
			return "", err
		}
		if len(val) == 0 {
			return fmt.Sprintf("有序集合 %s 为空或索引超出范围", key), nil
		}
		result = fmt.Sprintf("有序集合 %s:\n", key)
		for _, v := range val {
			result += fmt.Sprintf("  %s: %f\n", v.Member, v.Score)
		}
	} else {
		val, err := h.client.GetClient().ZRange(ctx, key, int64(start), int64(stop)).Result()
		if err != nil {
			return "", err
		}
		if len(val) == 0 {
			return fmt.Sprintf("有序集合 %s 为空或索引超出范围", key), nil
		}
		result = fmt.Sprintf("有序集合 %s:\n", key)
		for i, member := range val {
			result += fmt.Sprintf("  %d: %s\n", start+i, member)
		}
	}
	return result, nil
}

// HandleZRem 有序集合删除
func (h *RedisHandler) HandleZRem(key string, members []string) (string, error) {
	ctx := context.Background()
	interfaceMembers := make([]interface{}, len(members))
	for i, v := range members {
		interfaceMembers[i] = v
	}
	count, err := h.client.GetClient().ZRem(ctx, key, interfaceMembers...).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("从有序集合 %s 删除 %d 个成员", key, count), nil
}

// HandleDBSize 获取当前数据库的键数量
func (h *RedisHandler) HandleDBSize() (string, error) {
	ctx := context.Background()
	size, err := h.client.GetClient().DBSize(ctx).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("当前数据库键数量: %d", size), nil
}

// HandleFlushDB 清空当前数据库
func (h *RedisHandler) HandleFlushDB() (string, error) {
	ctx := context.Background()
	err := h.client.GetClient().FlushDB(ctx).Err()
	if err != nil {
		return "", err
	}
	return "已清空当前数据库", nil
}

// HandleInfo 获取 Redis 信息
func (h *RedisHandler) HandleInfo(section string) (string, error) {
	ctx := context.Background()
	info, err := h.client.GetClient().Info(ctx, section).Result()
	if err != nil {
		return "", err
	}
	return info, nil
}

// HandlePing 测试连接
func (h *RedisHandler) HandlePing() (string, error) {
	ctx := context.Background()
	pong, err := h.client.GetClient().Ping(ctx).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("PONG: %s (连接到 %s, 数据库 %d)", pong, h.config.Addr, h.config.DB), nil
}

// Helper function to parse interface{} to appropriate types
func parseValue(val interface{}) (string, error) {
	switch v := val.(type) {
	case string:
		return v, nil
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case bool:
		return strconv.FormatBool(v), nil
	case []interface{}:
		result := "["
		for i, item := range v {
			if i > 0 {
				result += ", "
			}
			str, err := parseValue(item)
			if err != nil {
				return "", err
			}
			result += str
		}
		result += "]"
		return result, nil
	default:
		return fmt.Sprintf("%v", v), nil
	}
}
