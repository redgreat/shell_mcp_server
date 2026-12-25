package mcp

import (
	"fmt"
	"sort"
	"sync"
)

// ToolRegistry 统一 MCP 工具注册中心。
// Streamable HTTP、SSE 与简化 HTTP 三套传输协议共享同一注册中心与分发链，避免多处维护不一致。
type ToolRegistry struct {
	mu    sync.RWMutex
	tools map[string]RegisteredTool
	order []string
}

func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]RegisteredTool),
	}
}

// Register 注册一个 MCP 工具。
func (r *ToolRegistry) Register(tool RegisteredTool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tools[tool.Definition.Name]; !exists {
		r.order = append(r.order, tool.Definition.Name)
	}
	r.tools[tool.Definition.Name] = tool
}

// Get 按名称查找已注册工具。
func (r *ToolRegistry) Get(name string) (RegisteredTool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tools[name]
	return t, ok
}

// ListDefinitions 返回全部或按过滤器筛选后的工具定义列表。
func (r *ToolRegistry) ListDefinitions(filter func(req ToolRequirement) bool) []ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	defs := make([]ToolDefinition, 0, len(r.order))
	for _, name := range r.order {
		t := r.tools[name]
		if filter != nil && !filter(t.Requirement) {
			continue
		}
		defs = append(defs, t.Definition)
	}
	return defs
}

// Call 通过统一注册中心执行指定工具。
func (r *ToolRegistry) Call(caller *CallerContext, name string, args map[string]interface{}) (interface{}, error) {
	tool, ok := r.Get(name)
	if !ok {
		return nil, fmt.Errorf("未知工具: %s", name)
	}
	if args == nil {
		args = map[string]interface{}{}
	}
	return tool.Handler(caller, args)
}

// ToolNames 返回按字母排序的工具名列表。
func (r *ToolRegistry) ToolNames() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := append([]string(nil), r.order...)
	sort.Strings(names)
	return names
}
