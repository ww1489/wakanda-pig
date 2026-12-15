package settings

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"wakanda-pig/internal/widget"
)

var mcpPlug = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><path d="M3 12h3m11-4h4m-4 8h4M6 9a4.5 4.5 0 0 1 4.5-4.5H15a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2h-4.5A4.5 4.5 0 0 1 6 15Z"/></svg>`))

// mcpEyeClosed and mcpEyeOpen are the Client Secret's reveal button: a
// shut eye with lashes while the secret is hidden.
var (
	mcpEyeClosed = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M3.5 10c2.2 2.8 5 4.2 8.5 4.2s6.3-1.4 8.5-4.2M6.3 12.9 4.8 15M12 14.2v2.6M17.7 12.9l1.5 2.1"/></svg>`))
	mcpEyeOpen   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M2.8 12S6.2 5.8 12 5.8 21.2 12 21.2 12 17.8 18.2 12 18.2 2.8 12 2.8 12Z"/><circle cx="12" cy="12" r="2.8"/></svg>`))
)

var mcpTransports = []choice[string]{{"stdio", "stdio"}, {"http", "HTTP"}, {"streamable-http", "Streamable HTTP"}, {"sse", "SSE"}}
var mcpHosts = []choice[string]{{"", "默认（有 Client ID 时为 localhost，否则为 127.0.0.1）"}, {"localhost", "localhost"}, {"127.0.0.1", "127.0.0.1"}}
var mcpName = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,80}$`)

type mcpOAuth struct {
	ClientID string   `json:"clientId,omitempty"`
	Scopes   []string `json:"scopes,omitempty"`
	Port     int      `json:"callbackPort,omitempty"`
	Host     string   `json:"callbackHost,omitempty"`
	Metadata string   `json:"authServerMetadataUrl,omitempty"`
}
type mcpConfig struct {
	Transport   string            `json:"transport"`
	Command     string            `json:"command,omitempty"`
	Args        []string          `json:"args,omitempty"`
	URL         string            `json:"url,omitempty"`
	Env         map[string]string `json:"env,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Timeout     int               `json:"timeoutMs,omitempty"`
	Description string            `json:"description,omitempty"`
	Enabled     bool              `json:"enabled"`
	OAuth       *mcpOAuth         `json:"oauth,omitempty"`
}
type mcpServer struct {
	name      string
	config    mcpConfig
	on        *ui.Signal[bool]
	hasSecret bool
}

func newMCPPage() settingsPage {
	servers := ui.NewSignalFunc([]*mcpServer{}, slices.Equal[[]*mcpServer])
	query, open := ui.NewSignal(""), ui.NewSignal(false)
	var editing *mcpServer
	edit := func(server *mcpServer) { editing = server; open.Set(true) }
	add := func() { edit(nil) }
	remove := func(server *mcpServer) {
		servers.Set(slices.DeleteFunc(slices.Clone(servers.Peek()), func(v *mcpServer) bool { return v == server }))
	}
	save := func(server *mcpServer) bool {
		list := slices.Clone(servers.Peek())
		for i, v := range list {
			if v == editing {
				list[i] = server
			} else if v.name == server.name {
				return false
			}
		}
		if editing == nil {
			list = append(list, server)
		}
		servers.Set(list)
		open.Set(false)
		return true
	}
	return settingsPage{actions: func() {
		ui.Button("").Label("添加服务器").Style(actionButton, s.Gap(4)).OnClick(add).Children(func() { widget.Icon("plus", 16); ui.Text("添加服务器") })
	}, body: func() {
		scrollPage("mcp", 672, 24, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(32), s.Gap(11), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("服务器 · %d", len(servers.Get())) }).Style(rowLabel, s.FontWeight(s.Medium), s.NoShrink(true))
				managementSearch(query, "搜索 MCP", "mcp-query")
			})
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(query.Get()))
				var rows []managementRow
				for _, server := range servers.Get() {
					if strings.Contains(strings.ToLower(server.name+" "+server.summary()+" "+server.config.Description), q) {
						rows = append(rows, func(hover *ui.Signal[bool]) { server.row(edit, remove, hover) })
					}
				}
				if len(rows) > 0 {
					managementGroup(rows)
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(176), s.Padding(2, 0, 0, 0), s.BorderWidth(1), s.BorderColor(widget.Line), s.BorderStyle(s.Dashed), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.TextColor(faint)).Children(func() {
					ui.Box().Style(s.MarginBottom(6)).Children(func() { ui.Icon(mcpPlug).Style(s.Width(24), s.Height(24)) })
					label := "尚未配置服务器"
					if q != "" {
						label = "没有匹配的服务器"
					}
					ui.Text(label).Style(rowLabel, s.TextColor(widget.Ink), s.FontWeight(s.Medium))
					ui.Button("添加服务器").Key("mcp-add").Label("空列表添加服务器").Style(actionButton).OnClick(add)
				})
			})
		})
		modal(open, func(panel ui.Element) { mcpEditor(panel, editing, func() { open.Set(false) }, save) })
	}}
}
func (v *mcpServer) summary() string {
	c := v.config
	if c.Transport == "stdio" {
		return strings.TrimSpace("STDIO · " + c.Command + " " + strings.Join(c.Args, " "))
	}
	for _, t := range mcpTransports {
		if c.Transport == t.value {
			return t.label + " · " + c.URL
		}
	}
	return "未设置端点"
}
func (v *mcpServer) row(edit, remove func(*mcpServer), hover *ui.Signal[bool]) {
	confirm, status := ui.NewSignal(false), ui.NewSignal("")
	pluginEntry{icon: "plug"}.tile()
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MarginLeft(6), s.Gap(2)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(v.name).Style(rowLabel, s.FontWeight(s.Semibold), s.SingleLine(true), s.Ellipsis("…"))
			transport, _, _ := strings.Cut(v.summary(), " · ")
			ui.Text(transport).Style(rowCaption, s.NoShrink(true))
		})
		if v.config.Description != "" {
			ui.Text(v.config.Description).Style(managementCaption)
		}
	})
	ui.Row().Style(s.MinWidth(120), s.Gap(10), s.Align(s.Center), s.Justify(s.End)).Children(func() {
		ui.Text(status).Style(rowCaption)
		pluginMore(v.name, hover, s.End, func(menu *ui.MenuParts) {
			managementOption(menu, "测试连接", "plug", func() { status.Set("暂时无法测试连接。") }).Disabled(func() bool { return !v.on.Get() })
			managementOption(menu, "编辑", "edit", func() { edit(v) })
			managementOption(menu, "删除", "trash", func() { confirm.Set(true) })
		})
		compactToggle(v.name, "mcp-"+v.name, v.on).Label(func() string {
			if v.on.Get() {
				return "停用 " + v.name
			}
			return "启用 " + v.name
		})
	})
	modal(confirm, func(panel ui.Element) {
		confirmDialog(panel, "删除 MCP server？", "从此设备删除 "+v.name+"？此操作无法撤销。", "删除", func() { confirm.Set(false) }, func() { confirm.Set(false); remove(v) })
	})
}

type mcpPair struct{ key, value *ui.Signal[string] }
type mcpDraft struct {
	name, transport, command, args, url, description, timeout *ui.Signal[string]
	id, secret, scopes, port, host, metadata                  *ui.Signal[string]
	enabled, advanced, savedSecret                            *ui.Signal[bool]
	pairs                                                     *ui.Signal[[]mcpPair]
}

func mcpNumber(i int) string {
	if i == 0 {
		return ""
	}
	return strconv.Itoa(i)
}
func mcpNewDraft(v *mcpServer) *mcpDraft {
	c := v.config
	o := c.OAuth
	if o == nil {
		o = &mcpOAuth{}
	}
	values := c.Headers
	if c.Transport == "stdio" {
		values = c.Env
	}
	var pairs []mcpPair
	for key, value := range values {
		pairs = append(pairs, mcpPair{ui.NewSignal(key), ui.NewSignal(value)})
	}
	args := slices.Clone(c.Args)
	for i, a := range args {
		if strings.ContainsAny(a, " \t\"") || a == "" {
			args[i] = strconv.Quote(a)
		}
	}
	return &mcpDraft{
		name: ui.NewSignal(v.name), transport: ui.NewSignal(c.Transport),
		command: ui.NewSignal(c.Command), args: ui.NewSignal(strings.Join(args, " ")), url: ui.NewSignal(c.URL),
		description: ui.NewSignal(c.Description), timeout: ui.NewSignal(mcpNumber(c.Timeout)),
		id: ui.NewSignal(o.ClientID), secret: ui.NewSignal(""), savedSecret: ui.NewSignal(v.hasSecret),
		scopes: ui.NewSignal(strings.Join(o.Scopes, " ")), port: ui.NewSignal(mcpNumber(o.Port)),
		host: ui.NewSignal(o.Host), metadata: ui.NewSignal(o.Metadata), enabled: ui.NewSignal(v.on.Peek()),
		advanced: ui.NewSignal(len(values) > 0 || c.Timeout != 0 || c.OAuth != nil || v.hasSecret),
		pairs:    ui.NewSignalFunc(pairs, slices.Equal[[]mcpPair]),
	}
}

var mcpArgs = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|'[^']*'|\S+`)

func (d *mcpDraft) server() (*mcpServer, string) {
	c := mcpConfig{Transport: d.transport.Get(), Description: strings.TrimSpace(d.description.Get()), Enabled: d.enabled.Get()}
	v := &mcpServer{name: strings.TrimSpace(d.name.Get()), config: c, on: ui.NewSignal(c.Enabled)}
	problem := ""
	pairs := map[string]string{}
	seen := map[string]bool{}
	for _, row := range d.pairs.Get() {
		key := strings.TrimSpace(row.key.Get())
		if key == "" && row.value.Get() == "" {
			continue
		}
		id := key
		if c.Transport != "stdio" {
			id = strings.ToLower(key)
		}
		if key == "" || seen[id] {
			problem = "请求头名称必须非空且不重复，值必须是字符串。"
			if c.Transport == "stdio" {
				problem = "环境变量必须使用非空键和字符串值。"
			}
		}
		seen[id] = true
		pairs[key] = row.value.Get()
	}
	if d.timeout.Get() != "" {
		c.Timeout, _ = strconv.Atoi(d.timeout.Get())
		if c.Timeout <= 0 {
			problem = "请输入正整数。"
		}
	}
	if c.Transport == "stdio" {
		c.Command = strings.TrimSpace(d.command.Get())
		c.Env = pairs
		for _, a := range mcpArgs.FindAllString(d.args.Peek(), -1) {
			if unquoted, err := strconv.Unquote(a); err == nil {
				a = unquoted
			} else if len(a) > 1 && a[0] == '\'' && a[len(a)-1] == '\'' {
				a = a[1 : len(a)-1]
			}
			c.Args = append(c.Args, a)
		}
	} else {
		c.URL = strings.TrimSpace(d.url.Get())
		c.Headers = pairs
		v.hasSecret = d.savedSecret.Get() || d.secret.Get() != ""
		o := &mcpOAuth{ClientID: strings.TrimSpace(d.id.Get()), Scopes: strings.Fields(strings.ReplaceAll(d.scopes.Get(), ",", " ")), Host: d.host.Get(), Metadata: strings.TrimSpace(d.metadata.Get())}
		if d.port.Get() != "" {
			o.Port, _ = strconv.Atoi(d.port.Get())
			if o.Port < 1024 || o.Port > 65535 {
				problem = "请输入 1024–65535 之间的端口"
			}
		}
		if o.ClientID != "" || len(o.Scopes) > 0 || o.Port != 0 || o.Host != "" || o.Metadata != "" || v.hasSecret {
			c.OAuth = o
		}
	}
	v.config = c
	return v, problem
}
func mcpNameError(name string) string {
	if name == "" {
		return "请输入服务器名称。"
	}
	if !mcpName.MatchString(name) {
		return "请输入 1–80 位字母、数字、点、下划线或连字符。"
	}
	return ""
}

func mcpURLError(address string) string {
	if address == "" {
		return "请输入服务器 URL。"
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || u.Scheme != "http" && u.Scheme != "https" {
		return "请输入有效的 HTTP 或 HTTPS URL。"
	}
	return ""
}

func (v *mcpServer) validate() string {
	if problem := mcpNameError(v.name); problem != "" {
		return problem
	}
	c := v.config
	switch c.Transport {
	case "stdio":
		if c.Command == "" {
			return "请输入命令。"
		}
	case "http", "streamable-http", "sse":
		if problem := mcpURLError(c.URL); problem != "" {
			return problem
		}
	default:
		return "请选择支持的传输方式。"
	}
	if c.Timeout < 0 {
		return "请输入正整数。"
	}
	if o := c.OAuth; o != nil {
		if o.Port != 0 && (o.Port < 1024 || o.Port > 65535) {
			return "请输入 1024–65535 之间的端口"
		}
		if o.Metadata != "" {
			u, err := url.Parse(o.Metadata)
			if err != nil || u.Hostname() == "" || u.Scheme != "https" {
				return "请输入 https:// 开头的地址"
			}
		}
		for key := range c.Headers {
			if strings.EqualFold(key, "authorization") {
				return "使用 OAuth 前请移除 Authorization 请求头"
			}
		}
	}
	return ""
}
func mcpParse(raw string) (*mcpServer, string) {
	var root map[string]json.RawMessage
	if json.Unmarshal([]byte(raw), &root) != nil {
		return nil, "JSON 语法无效。"
	}
	if wrap, ok := root["mcpServers"]; ok && len(root) == 1 {
		root = nil
		if json.Unmarshal(wrap, &root) != nil {
			return nil, "请输入 MCP server 配置对象。"
		}
	}
	if len(root) != 1 {
		return nil, "请输入且仅输入一个 MCP server 配置。"
	}
	for name, data := range root {
		c := mcpConfig{Enabled: true}
		decoder := json.NewDecoder(strings.NewReader(string(data)))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&c) != nil {
			return nil, "请移除当前传输方式不支持的字段。"
		}
		if c.Transport == "" {
			c.Transport = "stdio"
			if c.URL != "" {
				c.Transport = "http"
			}
		}
		v := &mcpServer{name: name, config: c, on: ui.NewSignal(c.Enabled)}
		return v, v.validate()
	}
	return nil, "请输入 MCP server 配置对象。"
}
func mcpEditor(panel ui.Element, editing *mcpServer, close func(), save func(*mcpServer) bool) {
	title, submit := "添加 MCP server", "添加服务器"
	v := editing
	if v == nil {
		v = &mcpServer{config: mcpConfig{Transport: "stdio"}, on: ui.NewSignal(true)}
	} else {
		title, submit = "编辑 MCP server", "保存更改"
	}
	draft := mcpNewDraft(v)
	mode, raw, problem := ui.NewSignal(0), ui.NewSignal(""), ui.NewSignal("")
	panel.Label(title).Style(s.Width(600), s.MaxWidth(s.Percent(96)), s.MaxHeight(s.Percent(92)), s.BorderWidth(0), s.Radius(20), s.Padding(20), s.Gap(0))
	ui.Row().Style(s.Height(28), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(widget.FontSize(20), s.FontWeight(s.Semibold))
		ui.Spacer()
		widget.IconButton("关闭", "close").Key("mcp-close").Style(managementIcon, s.MarginRight(-5), s.MarginBottom(8)).OnClick(close)
	})
	ui.Text("配置 Wakanda PiG 如何连接到这个 server").Style(rowLabel, s.TextColor(secondary), s.MarginTop(4), s.MarginBottom(36))
	ui.Row().Label("编辑模式").Role(ui.RoleTabList).Style(s.MarginLeft(4), s.Width(160), s.Height(32), s.Radius(8), s.Background(groupFill), s.Padding(2), s.MarginBottom(20)).Children(func() {
		for i, label := range []string{"表单", "JSON"} {
			selected := func() bool { return mode.Get() == i }
			ui.Button(label).Key("mcp-"+label).Role(ui.RoleTab).Checked(selected).Style(segmentStyle, s.Width(78), s.Radius(8), s.TextColor(faint), s.When(selected, s.TextColor(widget.Ink), s.Background(s.Palette.Background))).OnClick(func() {
				if mode.Peek() == i {
					return
				}
				problem.Set("")
				if i == 1 {
					server, _ := draft.server()
					name := server.name
					if name == "" {
						name = "my-mcp-server"
					}
					b, _ := json.MarshalIndent(map[string]mcpConfig{name: server.config}, "", "  ")
					raw.Set(string(b))
				} else if server, err := mcpParse(raw.Peek()); err == "" {
					if editing != nil {
						server.name = editing.name
					}
					server.hasSecret = draft.savedSecret.Peek() || draft.secret.Peek() != ""
					draft = mcpNewDraft(server)
				}
				mode.Set(i)
			})
		}
	})
	ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.Height(357), s.When(func() bool { return mode.Get() == 0 && editing != nil }, s.Height(283)), s.When(func() bool { return mode.Get() == 0 && draft.advanced.Get() }, s.Height(650))).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(16), s.Padding(0, 4)).Children(func() {
			ui.Dynamic(func() {
				if mode.Get() == 0 {
					draft.form(editing != nil)
					return
				}
				ui.Text("粘贴单个服务器配置或 `mcpServers` 对象。").Style(rowCaption)
				ui.TextArea(raw).Label("服务器配置 JSON").Style(s.Width(s.Fill), s.Height(340), s.Font("Consolas, monospace"), widget.FontSize(13))
			})
		})
	})
	ui.Dynamic(func() {
		if problem.Get() != "" {
			ui.Text(problem).Style(rowCaption, s.TextColor(s.Palette.Danger))
		}
	})
	invalid := func() bool {
		if mode.Get() == 1 {
			_, err := mcpParse(raw.Get())
			return err != ""
		}
		server, err := draft.server()
		return err != "" || server.validate() != ""
	}
	ui.Row().Style(s.Justify(s.End), s.Gap(16), s.MarginTop(20)).Children(func() {
		ui.Button("取消").Style(dialogButton, s.Background(widget.Ink.Alpha(.05))).OnClick(close)
		ui.Button(submit).Label("确认"+submit).Style(managementPrimary, s.Width(94), s.FontWeight(s.Semibold)).Disabled(invalid).OnClick(func() {
			server, err := draft.server()
			if mode.Peek() == 1 {
				server, err = mcpParse(raw.Peek())
				if err == "" && server.config.Transport != "stdio" {
					server.hasSecret = draft.savedSecret.Peek() || draft.secret.Peek() != ""
				}
			}
			if err == "" {
				err = server.validate()
			}
			if err != "" {
				problem.Set(err)
				return
			}
			if editing != nil {
				server.name = editing.name
			}
			if !save(server) {
				problem.Set("已存在同名的 MCP server。")
			}
		})
	})
}

var mcpControl = s.Of(s.Width(s.Fill), s.Height(36), s.Padding(0, 12), s.Radius(8), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(widget.Line), s.Focused(s.BorderColor(s.Palette.Accent)), s.TextColor(widget.Ink), s.PlaceholderColor(faint), widget.FontSize(14), s.Disabled(s.Background(groupFill), s.TextColor(faint)))

func mcpField(label string, body func()) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
		ui.Text(label).Style(rowLabel, s.Height(21), s.TextColor(secondary), s.FontWeight(s.Semibold))
		body()
	})
}
func mcpInput(label, placeholder string, value *ui.Signal[string], disabled bool) {
	mcpField(label, func() {
		touched := ui.NewSignal(false)
		message := func() string {
			if !touched.Get() {
				return ""
			}
			v := strings.TrimSpace(value.Get())
			switch label {
			case "Server 名称":
				return mcpNameError(v)
			case "命令":
				if v == "" {
					return "请输入命令。"
				}
			case "URL":
				return mcpURLError(v)
			case "超时（毫秒）":
				if n, err := strconv.Atoi(v); v != "" && (err != nil || n <= 0) {
					return "请输入正整数。"
				}
			case "回调端口":
				if n, err := strconv.Atoi(v); v != "" && (err != nil || n < 1024 || n > 65535) {
					return "请输入 1024–65535 之间的端口"
				}
			case "授权服务器元数据 URL":
				if u, err := url.Parse(v); v != "" && (err != nil || u.Hostname() == "" || u.Scheme != "https") {
					return "请输入 https:// 开头的地址"
				}
			}
			return ""
		}
		secret := label == "Client Secret"
		hidden := ui.NewSignal(true)
		ui.Box().Style(s.Width(s.Fill)).Children(func() {
			ui.TextInput(value).Placeholder(placeholder).Password(func() bool { return secret && hidden.Get() }).Label(label).Disabled(disabled).FocusRing(false).OnFocusLeave(func() { touched.Set(true) }).Style(mcpControl, s.When(func() bool { return message() != "" }, s.BorderColor(s.Palette.Danger)), s.When(func() bool { return secret }, s.PaddingRight(40)))
			if secret {
				ui.Button("").Label(func() string {
					if hidden.Get() {
						return "显示 Client Secret"
					}
					return "隐藏 Client Secret"
				}).Style(widget.Plain, s.Position(s.Absolute), s.Right(8), s.Top(6), s.Width(24), s.Height(24), s.Radius(6), s.TextColor(faint), s.Hover(s.TextColor(widget.Ink))).OnClick(func() { hidden.Set(!hidden.Peek()) }).Children(func() {
					ui.Dynamic(func() {
						eye := mcpEyeOpen
						if hidden.Get() {
							eye = mcpEyeClosed
						}
						ui.Icon(eye).Style(s.Width(18), s.Height(18))
					})
				})
			}
		})
		ui.Dynamic(func() {
			if msg := message(); msg != "" {
				ui.Text(msg).Style(rowCaption, s.TextColor(s.Palette.Danger))
			}
		})
	})
}
func mcpSelect(label, key string, get func() string, options []choice[string], set func(string)) {
	active := ui.NewSignal(false)
	pickMenu(label, key, get, options, set, s.Of(widget.Plain, mcpControl, s.When(active.Get, s.BorderColor(s.Palette.Accent)), s.Justify(s.SpaceBetween)), s.Of(selectPanel, s.Gap(1)), selectRow, func(open *ui.Signal[bool]) {
		ui.Watch(open.Get, func(show, _ bool) { active.Set(show) })
		selectChevron()
	})
}
func mcpLine(body func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center)).Children(body)
}
func (d *mcpDraft) form(editing bool) {
	mcpLine(func() {
		mcpInput("Server 名称", "my-server", d.name, editing)
		mcpField("传输方式", func() {
			mcpSelect("传输方式", "mcp-transport", d.transport.Get, mcpTransports, func(value string) {
				if value != d.transport.Peek() {
					d.pairs.Set(nil)
					d.transport.Set(value)
				}
			})
		})
	})
	ui.Dynamic(func() {
		if d.transport.Get() == "stdio" {
			mcpLine(func() {
				mcpInput("命令", "npx", d.command, false)
				mcpInput("参数", "-y @example/mcp-server", d.args, false)
			})
		} else {
			mcpInput("URL", "https://example.com/mcp", d.url, false)
		}
	})
	mcpInput("描述", "这个 server 提供什么能力？", d.description, false)
	if !editing {
		ui.Row().Style(s.Width(s.Fill), s.Height(58), s.BorderWidth(1), s.BorderColor(widget.Line), s.Radius(12), s.Padding(0, 12), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1)).Children(func() {
				ui.Text("启用").Style(rowLabel)
				ui.Text("允许 Wakanda PiG 使用此服务。").Style(smallText, s.TextColor(faint))
			})
			compactToggle("启用", "mcp-enabled", d.enabled)
		})
	}
	ui.Button("").Key("mcp-advanced").Label("高级选项").Style(widget.Plain, s.Width(s.Fill), s.Height(30), s.Justify(s.Start)).OnClick(func() { d.advanced.Set(!d.advanced.Peek()) }).Children(func() {
		ui.Text("高级选项").Style(rowLabel, s.FontWeight(s.Semibold))
		ui.Spacer()
		ui.Dynamic(func() {
			if d.advanced.Get() {
				widget.Icon("up", 14)
			} else {
				selectChevron()
			}
		})
	})
	ui.Dynamic(func() {
		if !d.advanced.Get() {
			return
		}
		stdio := d.transport.Get() == "stdio"
		label, add := "请求头", "添加请求头"
		if stdio {
			label, add = "环境变量", "添加变量"
		}
		mcpLine(func() {
			ui.Text(label).Style(rowLabel, s.TextColor(secondary))
			ui.Spacer()
			ui.Button("").Label(add).Style(widget.Plain, s.Height(28), s.Padding(0, 6), s.Gap(6), s.Radius(8), rowLabel, s.Hover(s.Background(widget.Ink.Alpha(.05)))).OnClick(func() { d.pairs.Set(append(slices.Clone(d.pairs.Peek()), mcpPair{ui.NewSignal(""), ui.NewSignal("")})) }).Children(func() {
				widget.Icon("plus", 16)
				ui.Text(add)
			})
		})
		ui.Dynamic(func() {
			for i, pair := range d.pairs.Get() {
				mcpLine(func() {
					ui.TextInput(pair.key).Placeholder("键").Label(fmt.Sprintf("第 %d 个%s键", i+1, label)).Style(s.Grow(1), s.MinWidth(0))
					ui.TextInput(pair.value).Placeholder("值").Label(fmt.Sprintf("第 %d 个%s值", i+1, label)).Style(s.Grow(1), s.MinWidth(0))
					widget.IconButton(fmt.Sprintf("删除第 %d 行%s", i+1, label), "trash").OnClick(func() { d.pairs.Set(slices.Delete(slices.Clone(d.pairs.Peek()), i, i+1)) })
				})
			}
		})
		mcpInput("超时（毫秒）", "30000", d.timeout, false)
		if stdio {
			return
		}
		// OAuth is a bordered card, 12 in and 12 round.
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(16), s.Radius(12), s.BorderWidth(1), s.BorderColor(widget.Line)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("OAuth").Style(rowLabel, s.FontWeight(s.Semibold))
				ui.Text("可选。留空时自动发现授权服务器。").Style(rowCaption)
			})
			mcpLine(func() {
				mcpInput("Client ID", "预注册的 Client ID", d.id, false)
				ui.Dynamic(func() {
					placeholder := "仅机密客户端需要"
					if d.savedSecret.Get() {
						placeholder = "输入新的 Secret 以替换"
					}
					mcpInput("Client Secret", placeholder, d.secret, false)
				})
			})
			ui.Dynamic(func() {
				if d.savedSecret.Get() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text("已保存 Client Secret。").Style(rowCaption, s.TextColor(faint))
						ui.Button("移除").Label("移除 Client Secret").Style(widget.Plain, rowCaption, s.Underline(true), s.Hover(s.TextColor(widget.Ink))).OnClick(func() { d.secret.Set(""); d.savedSecret.Set(false) })
					})
				}
			})
			mcpInput("Scopes", "用空格分隔，例如 read write", d.scopes, false)
			mcpLine(func() {
				mcpInput("回调端口", "自动", d.port, false)
				mcpField("回调主机", func() { mcpSelect("回调主机", "mcp-host", d.host.Get, mcpHosts, d.host.Set) })
			})
			mcpInput("授权服务器元数据 URL", "https://auth.example.com/.well-known/openid-configuration", d.metadata, false)
		})
	})
}
