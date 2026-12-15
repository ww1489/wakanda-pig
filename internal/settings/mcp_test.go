package settings

import "testing"

func TestMCPAddAndFilter(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "MCP")
	click(t, tt, "空列表添加服务器")
	click(t, tt, "Server 名称")
	tt.Type("example")
	click(t, tt, "传输方式")
	for _, label := range []string{"stdio", "HTTP", "Streamable HTTP", "SSE"} {
		if !tt.HasExactText(label) {
			t.Fatalf("missing transport %s", label)
		}
	}
	click(t, tt, "Streamable HTTP")
	click(t, tt, "URL")
	tt.Type("https://example.com/mcp")
	click(t, tt, "高级选项")
	click(t, tt, "添加请求头")
	click(t, tt, "第 1 个请求头键")
	tt.Type("Accept")
	click(t, tt, "第 1 个请求头值")
	tt.Type("application/json")
	click(t, tt, "JSON")
	if !tt.HasExactText("粘贴单个服务器配置或 `mcpServers` 对象。") {
		t.Fatal("missing JSON editor")
	}
	click(t, tt, "确认添加服务器")
	if !tt.HasExactText("服务器 · 1") || !tt.HasExactText("example") {
		t.Fatal("server was not added")
	}
	click(t, tt, "停用 example")
	if _, ok := tt.Find("启用 example"); !ok {
		t.Fatal("server toggle did not change")
	}
	click(t, tt, "搜索 MCP")
	tt.Type("no-match")
	if !tt.HasExactText("没有匹配的服务器") {
		t.Fatal("missing empty search state")
	}
}
func TestMCPFormValidation(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "MCP")
	click(t, tt, "添加服务器")
	click(t, tt, "Server 名称")
	click(t, tt, "命令")
	if !tt.HasExactText("请输入服务器名称。") {
		t.Fatal("missing name validation")
	}
	click(t, tt, "Server 名称")
	tt.Type("local")
	click(t, tt, "命令")
	tt.Type("npx")
	click(t, tt, "确认添加服务器")
	if !tt.HasExactText("STDIO") || !tt.HasExactText("local") {
		t.Fatal("expected local server summary")
	}
	click(t, tt, "local 的更多操作")
	click(t, tt, "编辑")
	if !tt.HasExactText("编辑 MCP server") {
		t.Fatal("edit dialog did not open")
	}
}
