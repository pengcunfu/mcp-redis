package tools

import (
	"context"

	"github.com/pengcunfu/go-mcp-redis/handler"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterTools 注册所有 MCP 工具
func RegisterTools(s *server.MCPServer, h *handler.RedisHandler) {
	// 基础操作工具
	pingTool := mcp.NewTool(
		"ping",
		mcp.WithDescription("测试与 Redis 服务器的连接"),
	)
	setTool := mcp.NewTool(
		"set",
		mcp.WithDescription("设置键值对。可选地设置过期时间（秒）"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("键名"),
		),
		mcp.WithString("value",
			mcp.Required(),
			mcp.Description("键值"),
		),
		mcp.WithNumber("expiration",
			mcp.Description("过期时间（秒），0 表示永不过期"),
		),
	)
	getTool := mcp.NewTool(
		"get",
		mcp.WithDescription("获取键的值"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("键名"),
		),
	)
	delTool := mcp.NewTool(
		"del",
		mcp.WithDescription("删除一个或多个键"),
		mcp.WithArray("keys",
			mcp.Required(),
			mcp.Description("键名数组"),
			mcp.Items(map[string]interface{}{
				"type": "string",
			}),
		),
	)
	existsTool := mcp.NewTool(
		"exists",
		mcp.WithDescription("检查一个或多个键是否存在"),
		mcp.WithArray("keys",
			mcp.Required(),
			mcp.Description("键名数组"),
			mcp.Items(map[string]interface{}{
				"type": "string",
			}),
		),
	)
	keysTool := mcp.NewTool(
		"keys",
		mcp.WithDescription("查找所有匹配给定模式的键"),
		mcp.WithString("pattern",
			mcp.Required(),
			mcp.Description("匹配模式，如: *, user:*, cache:*"),
		),
	)
	typeTool := mcp.NewTool(
		"type",
		mcp.WithDescription("获取键的类型"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("键名"),
		),
	)
	ttlTool := mcp.NewTool(
		"ttl",
		mcp.WithDescription("获取键的剩余过期时间"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("键名"),
		),
	)
	expireTool := mcp.NewTool(
		"expire",
		mcp.WithDescription("设置键的过期时间（秒）"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("键名"),
		),
		mcp.WithNumber("seconds",
			mcp.Required(),
			mcp.Description("过期时间（秒）"),
		),
	)

	// 数字操作工具
	incrTool := mcp.NewTool(
		"incr",
		mcp.WithDescription("将键中存储的数字值加一"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("键名"),
		),
	)
	decrTool := mcp.NewTool(
		"decr",
		mcp.WithDescription("将键中存储的数字值减一"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("键名"),
		),
	)

	// 哈希操作工具
	hsetTool := mcp.NewTool(
		"hset",
		mcp.WithDescription("设置哈希表中的字段值"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("哈希键名"),
		),
		mcp.WithString("field",
			mcp.Required(),
			mcp.Description("字段名"),
		),
		mcp.WithString("value",
			mcp.Required(),
			mcp.Description("字段值"),
		),
	)
	hgetTool := mcp.NewTool(
		"hget",
		mcp.WithDescription("获取哈希表中指定字段的值"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("哈希键名"),
		),
		mcp.WithString("field",
			mcp.Required(),
			mcp.Description("字段名"),
		),
	)
	hgetallTool := mcp.NewTool(
		"hgetall",
		mcp.WithDescription("获取哈希表中所有字段和值"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("哈希键名"),
		),
	)
	hdelTool := mcp.NewTool(
		"hdel",
		mcp.WithDescription("删除哈希表中的一个或多个字段"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("哈希键名"),
		),
		mcp.WithArray("fields",
			mcp.Required(),
			mcp.Description("字段名数组"),
			mcp.Items(map[string]interface{}{"type": "string"}),
		),
	)

	// 列表操作工具
	lpushTool := mcp.NewTool(
		"lpush",
		mcp.WithDescription("将一个或多个值插入到列表头部"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("列表键名"),
		),
		mcp.WithArray("values",
			mcp.Required(),
			mcp.Description("要插入的值数组"),
			mcp.Items(map[string]interface{}{"type": "string"}),
		),
	)
	rpushTool := mcp.NewTool(
		"rpush",
		mcp.WithDescription("将一个或多个值插入到列表尾部"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("列表键名"),
		),
		mcp.WithArray("values",
			mcp.Required(),
			mcp.Description("要插入的值数组"),
			mcp.Items(map[string]interface{}{"type": "string"}),
		),
	)
	lrangeTool := mcp.NewTool(
		"lrange",
		mcp.WithDescription("获取列表指定范围内的元素"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("列表键名"),
		),
		mcp.WithNumber("start",
			mcp.Required(),
			mcp.Description("起始位置，0 表示第一个元素，-1 表示最后一个"),
		),
		mcp.WithNumber("stop",
			mcp.Required(),
			mcp.Description("结束位置"),
		),
	)
	llenTool := mcp.NewTool(
		"llen",
		mcp.WithDescription("获取列表长度"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("列表键名"),
		),
	)
	lpopTool := mcp.NewTool(
		"lpop",
		mcp.WithDescription("移出并获取列表头部元素"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("列表键名"),
		),
	)
	rpopTool := mcp.NewTool(
		"rpop",
		mcp.WithDescription("移出并获取列表尾部元素"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("列表键名"),
		),
	)

	// 集合操作工具
	saddTool := mcp.NewTool(
		"sadd",
		mcp.WithDescription("向集合添加一个或多个成员"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("集合键名"),
		),
		mcp.WithArray("members",
			mcp.Required(),
			mcp.Description("成员数组"),
			mcp.Items(map[string]interface{}{"type": "string"}),
		),
	)
	smembersTool := mcp.NewTool(
		"smembers",
		mcp.WithDescription("获取集合中的所有成员"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("集合键名"),
		),
	)
	sismemberTool := mcp.NewTool(
		"sismember",
		mcp.WithDescription("判断成员是否是集合的成员"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("集合键名"),
		),
		mcp.WithString("member",
			mcp.Required(),
			mcp.Description("成员值"),
		),
	)
	sremTool := mcp.NewTool(
		"srem",
		mcp.WithDescription("移除集合中一个或多个成员"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("集合键名"),
		),
		mcp.WithArray("members",
			mcp.Required(),
			mcp.Description("成员数组"),
			mcp.Items(map[string]interface{}{"type": "string"}),
		),
	)

	// 有序集合操作工具
	zaddTool := mcp.NewTool(
		"zadd",
		mcp.WithDescription("向有序集合添加一个或多个成员，或更新已存在成员的分数"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("有序集合键名"),
		),
		mcp.WithObject("members",
			mcp.Required(),
			mcp.Description("成员和分数的映射对象，如: {\"member1\": 1.5, \"member2\": 2.0}"),
		),
	)
	zrangeTool := mcp.NewTool(
		"zrange",
		mcp.WithDescription("通过索引区间返回有序集合中指定区间内的成员"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("有序集合键名"),
		),
		mcp.WithNumber("start",
			mcp.Required(),
			mcp.Description("起始位置，0 表示第一个成员，-1 表示最后一个"),
		),
		mcp.WithNumber("stop",
			mcp.Required(),
			mcp.Description("结束位置"),
		),
		mcp.WithBoolean("withScores",
			mcp.Description("是否返回分数，默认 false"),
		),
	)
	zremTool := mcp.NewTool(
		"zrem",
		mcp.WithDescription("移除有序集合中的一个或多个成员"),
		mcp.WithString("key",
			mcp.Required(),
			mcp.Description("有序集合键名"),
		),
		mcp.WithArray("members",
			mcp.Required(),
			mcp.Description("成员数组"),
			mcp.Items(map[string]interface{}{"type": "string"}),
		),
	)

	// 服务器信息工具
	dbsizeTool := mcp.NewTool(
		"dbsize",
		mcp.WithDescription("返回当前数据库的键数量"),
	)
	flushdbTool := mcp.NewTool(
		"flushdb",
		mcp.WithDescription("清空当前数据库的所有键（危险操作）"),
	)
	infoTool := mcp.NewTool(
		"info",
		mcp.WithDescription("获取 Redis 服务器的信息和统计"),
		mcp.WithString("section",
			mcp.Description("信息部分: server, clients, memory, persistence, stats, replication, cpu, cluster, keyspace。默认为所有信息"),
		),
	)

	// 注册基础操作工具
	s.AddTool(pingTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandlePing()
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(setTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		value := request.Params.Arguments["value"].(string)
		expiration := 0
		if exp, ok := request.Params.Arguments["expiration"].(float64); ok {
			expiration = int(exp)
		}
		result, err := h.HandleSet(key, value, expiration)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(getTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleGet(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(delTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		keys := request.Params.Arguments["keys"].([]interface{})
		keyStrings := make([]string, len(keys))
		for i, k := range keys {
			keyStrings[i] = k.(string)
		}
		result, err := h.HandleDel(keyStrings)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(existsTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		keys := request.Params.Arguments["keys"].([]interface{})
		keyStrings := make([]string, len(keys))
		for i, k := range keys {
			keyStrings[i] = k.(string)
		}
		result, err := h.HandleExists(keyStrings)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(keysTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleKeys(request.Params.Arguments["pattern"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(typeTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleType(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(ttlTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleTTL(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(expireTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		seconds := int(request.Params.Arguments["seconds"].(float64))
		result, err := h.HandleExpire(key, seconds)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	// 注册数字操作工具
	s.AddTool(incrTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleIncr(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(decrTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleDecr(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	// 注册哈希操作工具
	s.AddTool(hsetTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		field := request.Params.Arguments["field"].(string)
		value := request.Params.Arguments["value"].(string)
		result, err := h.HandleHSet(key, field, value)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(hgetTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		field := request.Params.Arguments["field"].(string)
		result, err := h.HandleHGet(key, field)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(hgetallTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleHGetAll(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(hdelTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		fields := request.Params.Arguments["fields"].([]interface{})
		fieldStrings := make([]string, len(fields))
		for i, f := range fields {
			fieldStrings[i] = f.(string)
		}
		result, err := h.HandleHDel(key, fieldStrings)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	// 注册列表操作工具
	s.AddTool(lpushTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		values := request.Params.Arguments["values"].([]interface{})
		valueStrings := make([]string, len(values))
		for i, v := range values {
			valueStrings[i] = v.(string)
		}
		result, err := h.HandleLPush(key, valueStrings)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(rpushTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		values := request.Params.Arguments["values"].([]interface{})
		valueStrings := make([]string, len(values))
		for i, v := range values {
			valueStrings[i] = v.(string)
		}
		result, err := h.HandleRPush(key, valueStrings)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(lrangeTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		start := int(request.Params.Arguments["start"].(float64))
		stop := int(request.Params.Arguments["stop"].(float64))
		result, err := h.HandleLRange(key, start, stop)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(llenTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleLLen(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(lpopTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleLPop(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(rpopTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleRPop(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	// 注册集合操作工具
	s.AddTool(saddTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		members := request.Params.Arguments["members"].([]interface{})
		memberStrings := make([]string, len(members))
		for i, m := range members {
			memberStrings[i] = m.(string)
		}
		result, err := h.HandleSAdd(key, memberStrings)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(smembersTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleSMembers(request.Params.Arguments["key"].(string))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(sismemberTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		member := request.Params.Arguments["member"].(string)
		result, err := h.HandleSIsMember(key, member)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(sremTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		members := request.Params.Arguments["members"].([]interface{})
		memberStrings := make([]string, len(members))
		for i, m := range members {
			memberStrings[i] = m.(string)
		}
		result, err := h.HandleSRem(key, memberStrings)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	// 注册有序集合操作工具
	s.AddTool(zaddTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		membersMap := request.Params.Arguments["members"].(map[string]interface{})
		members := make(map[string]float64)
		for k, v := range membersMap {
			if f, ok := v.(float64); ok {
				members[k] = f
			}
		}
		result, err := h.HandleZAdd(key, members)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(zrangeTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		start := int(request.Params.Arguments["start"].(float64))
		stop := int(request.Params.Arguments["stop"].(float64))
		withScores := false
		if ws, ok := request.Params.Arguments["withScores"].(bool); ok {
			withScores = ws
		}
		result, err := h.HandleZRange(key, start, stop, withScores)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(zremTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := request.Params.Arguments["key"].(string)
		members := request.Params.Arguments["members"].([]interface{})
		memberStrings := make([]string, len(members))
		for i, m := range members {
			memberStrings[i] = m.(string)
		}
		result, err := h.HandleZRem(key, memberStrings)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	// 注册服务器信息工具
	s.AddTool(dbsizeTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleDBSize()
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(flushdbTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := h.HandleFlushDB()
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})

	s.AddTool(infoTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		section := ""
		if sec, ok := request.Params.Arguments["section"].(string); ok {
			section = sec
		}
		result, err := h.HandleInfo(section)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(result), nil
	})
}
