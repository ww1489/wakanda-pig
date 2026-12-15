package settings

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"wakanda-pig/internal/widget"
)

type connectionsDevice struct {
	name, host, port, user, identity string
	auth                             int
	enabled                          *ui.Signal[bool]
}

func newConnectionsPage() settingsPage {
	tab := ui.NewSignal(0)
	devices := ui.NewSignalFunc([]connectionsDevice{}, slices.Equal[[]connectionsDevice])
	dialog := ui.NewSignal("")
	selected := ui.NewSignal(-1)
	code := ui.NewSignal(1234)
	closeDialog := func() { dialog.Set("") }
	save := func(d connectionsDevice) {
		list := slices.Clone(devices.Peek())
		if i := selected.Peek(); i >= 0 {
			list[i] = d
		} else {
			d.enabled = ui.NewSignal(true)
			list = append(list, d)
		}
		devices.Set(list)
		closeDialog()
	}
	add := func() {
		selected.Set(-1)
		dialog.Set([]string{"配对码", "添加设备", "添加 SSH 连接"}[tab.Peek()])
	}
	return settingsPage{body: func() {
		scrollPage("connections", 704, 24, func() {
			ui.Row().Role(ui.RoleTabList).Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				for i, label := range []string{"控制这台电脑", "控制其他设备", "SSH"} {
					ui.Button(label).Role(ui.RoleTab).Key("connections-tab-"+label).Style(settingsScopeTab, smallText, s.FontWeight(s.Medium)).Checked(func() bool { return tab.Get() == i }).OnClick(func() { tab.Set(i) })
				}
			})
			ui.Dynamic(func() {
				current := tab.Get()
				var rows []func()
				for i, d := range devices.Get() {
					if current == 0 || (current == 2) != (d.host != "") {
						continue
					}
					rows = append(rows, func() {
						connectionsRow(i, d, func(action string) { selected.Set(i); dialog.Set(action) }, func() { devices.Set(slices.Delete(slices.Clone(devices.Peek()), i, i+1)) })
					})
				}
				if len(rows) > 0 {
					group(rows...)
					ui.Row().Style(s.Justify(s.End)).Children(func() { ui.Button("添加").Style(actionButton).OnClick(add) })
					return
				}
				title := []string{"添加设备", "通过这台电脑控制的设备", "通过 SSH 连接远程服务器"}[current]
				subtitle := []string{"添加设备以控制这台电脑", "尚未添加设备", "连接远程服务器，在远端读取文件、运行命令和执行任务"}[current]
				ui.Row().Style(groupStyle, s.Height(78), s.Padding(16), s.Gap(8), s.Align(s.Center)).Children(func() {
					widget.Icon([]string{"phone", "laptop", "ssh"}[current], 20)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4), s.Padding(2, 0, 0, 0)).Children(func() {
						ui.Text(title).Style(rowLabel, s.FontWeight(s.Medium))
						ui.Text(subtitle).Style(rowCaption, s.MaxLines(2))
					})
					ui.Button("添加").Key("connections-add").Style(actionButton).OnClick(add)
				})
			})
		})
		modalFor(dialog, func(title string, panel ui.Element) {
			ssh := strings.Contains(title, "SSH")
			width, pad, size, closeSize := float32(480), float32(20), float32(18), float32(26)
			if ssh {
				width, size, closeSize = 600, 20, 30
			} else if title == "配对码" {
				pad, size = 24, 20
			}
			panel.Label(title).Style(s.Width(width), s.MaxWidth(width), s.Padding(pad), s.Gap(16), s.Radius(20), s.BorderWidth(0), s.Shadow(s.BoxShadow{}), s.Background(s.Palette.Background))
			ui.Row().Style(s.Align(s.Center), s.Height(max(size+8, closeSize)), s.Gap(8), s.When(ssh, s.MarginBottom(4))).Children(func() {
				ui.Text(title).Style(widget.FontSize(size), s.FontWeight(s.Semibold), s.Grow(1))
				dialogClose(closeSize, 18, closeDialog).Key("connections-close")
			})
			var d connectionsDevice
			if i := selected.Peek(); i >= 0 {
				d = devices.Peek()[i]
			}
			switch title {
			case "配对码":
				ui.Text("在 MiniMax App 的侧边栏中打开 Wakanda PiG，输入配对码。").Style(rowLabel, s.TextColor(secondary), s.MaxLines(2))
				ui.Text(func() string { return fmt.Sprintf("%04d", code.Get()) }).Style(widget.FontSize(16), s.Padding(16, 0, 12, 0))
				ui.Row().Style(s.Gap(16), s.Justify(s.End)).Children(func() {
					ui.Button("取消").Style(dialogButton, actionButton, s.Height(36)).OnClick(closeDialog)
					ui.Button("重新获取").Style(primaryDialogButton).OnClick(func() { code.Set((code.Peek() + 2347) % 10000) })
				})
			case "添加设备":
				ui.Column().Style(s.Padding(0, 0, 4, 6)).Children(func() {
					for i, line := range []string{"在要控制的电脑上打开 Wakanda PiG 应用，或通过 SSH 连接到该电脑", "前往设置-连接-控制这台 Mac 或 PC，然后点击添加。对于 SSH 连接，选择 SSH 标签页并点击 ⧉", "在下方输入配对码"} {
						ui.Row().Style(s.Gap(4), s.Align(s.Start), smallText, s.LineHeight(20.0/13), s.TextColor(secondary)).Children(func() {
							ui.Text(fmt.Sprintf("%d.", i+1))
							ui.Text(line).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(4))
						})
					}
				})
				ui.OneTimeCodeInput(ui.NewSignal("")).Length(4).OnComplete(func(string) { save(connectionsDevice{name: "电脑"}) }).Label("配对码").AutoFocus().Style(s.Width(s.Fill), s.Height(62), s.Gap(8), s.Radius(12), s.BorderColor(widget.Line))
			case "重命名设备":
				name := ui.NewSignal(d.name)
				ui.TextInput(name).Placeholder("输入设备名称").Label("输入设备名称").Style(s.Width(s.Fill))
				ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
					ui.Button("取消").Style(actionButton).OnClick(closeDialog)
					ui.Button("确认").Disabled(func() bool { v := strings.TrimSpace(name.Get()); return v == "" || v == d.name }).OnClick(func() { d.name = strings.TrimSpace(name.Peek()); save(d) })
				})
			case "详情":
				ui.Text("已登录设备").Style(rowCaption)
				for _, label := range []string{"主机", "操作系统/架构", "版本", "上次在线"} {
					value := "连接状态暂不可用"
					if label == "主机" {
						value = d.name
					}
					settingRow(label, "", func() { ui.Text(value).Style(rowLabel) })
				}
			default:
				connectionsSSH(d, save, closeDialog)
			}
		})
	}}
}

func connectionsRow(index int, d connectionsDevice, open func(string), remove func()) {
	ssh := d.host != ""
	desc := "当前已连接"
	actions := []string{"详情", "重命名", "停止控制"}
	if ssh {
		desc = d.host + " · 等待连接"
		actions = []string{"编辑", "删除"}
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(70), s.Padding(0, 8, 0, 12), s.Gap(12), s.Align(s.Center)).Children(func() {
		if ssh {
			widget.Icon("ssh", 20)
		} else {
			widget.Icon("laptop", 20)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(d.name).Style(rowLabel, s.SingleLine(true), s.Ellipsis("…"))
				if !ssh {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Palette.Danger), s.When(d.enabled.Get, s.Background(s.Hex("#00B578"))))
				}
			})
			ui.Text(func() string {
				if !ssh && !d.enabled.Get() {
					return "已停用"
				}
				return desc
			}).Style(rowCaption)
		})
		if !ssh {
			compactToggle("启用或停用 "+d.name, fmt.Sprintf("connection-%d", index), d.enabled)
		}
		menu := ui.MenuBase(ui.NewSignal(false))
		menu.Trigger.Label("设备操作").Style(widget.IconButtonStyle, s.Width(24), s.Height(24), s.Padding(4), s.TextColor(faint)).Children(func() { widget.Icon("more", 16) })
		menu.Popup(func(panel ui.Element) {
			panel.Style(selectPanel, s.MinWidth(136))
			for _, a := range actions {
				menu.Item().Label(a).Style(selectRow, s.Gap(8), s.When(a == "删除" || a == "停止控制", s.TextColor(s.Palette.Danger))).OnClick(func() {
					switch a {
					case "删除", "停止控制":
						remove()
					case "重命名":
						open("重命名设备")
					case "编辑":
						open("编辑 SSH 连接")
					default:
						open(a)
					}
				}).Children(func() {
					widget.Icon(map[string]string{"详情": "info", "重命名": "edit", "编辑": "edit", "删除": "trash", "停止控制": "trash"}[a], 16)
					ui.Text(a)
				})
			}
		}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4})
	})
}

var primaryDialogButton = s.Of(dialogButton, s.Padding(0), s.Radius(8), s.Background(widget.Ink), s.TextColor(s.Palette.Background), s.Hover(s.Background(widget.Ink.Alpha(.86))), s.Disabled(s.Background(widget.Ink.Alpha(.26)), s.TextColor(s.Palette.Background), s.Opacity(1)))

// connectionsHosts are the sample Host entries of ~/.ssh/config that the
// SSH dialog offers to add.
var connectionsHosts = []struct{ alias, target string }{
	{"github.com", "git@github.com"},
	{"dev-box", "ubuntu@192.168.1.20:2222"},
	{"build-server", "ci@10.0.0.8"},
}

func connectionsSSH(d connectionsDevice, save func(connectionsDevice), cancel func()) {
	manual := ui.NewSignal(d.host != "")
	name, host, port := ui.NewSignal(d.name), ui.NewSignal(d.host), ui.NewSignal(d.port)
	auth := ui.NewSignal(d.auth)
	user, identity := ui.NewSignal(d.user), ui.NewSignal(d.identity)
	password, remember := ui.NewSignal(""), ui.NewSignal(true)
	field := func(label, placeholder string, value *ui.Signal[string]) {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Text(label).Style(rowLabel, s.LineHeight(18.5/14), s.FontWeight(s.Medium))
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(value).Password(value == password).Placeholder(placeholder).Label(label).Style(s.Grow(1), s.MinWidth(0), s.Height(36), s.Padding(0, 12), s.BorderColor(widget.Line), s.Background(s.Palette.Background), s.Radius(8), rowLabel, s.PlaceholderColor(faint))
				if value == identity {
					ui.Button("").Label("选择身份文件").Key("ssh-identity").Style(widget.Plain, s.Width(30), s.Height(30), s.Radius(8), s.TextColor(secondary), s.Hover(s.Background(widget.Ink.Alpha(.05)))).OnClick(func() { identity.Set("~/.ssh/id_ed25519") }).Children(func() { widget.Icon("folder-plus", 18) })
				}
			})
		})
	}
	ui.Dynamic(func() {
		if !manual.Get() {
			picked := ui.NewSignal(-1)
			ui.Column().Style(s.Width(s.Fill), s.Height(278), s.Gap(8)).Children(func() {
				for i, h := range connectionsHosts {
					ui.RadioBase(picked, i).Label(h.alias).Key("ssh-host-"+h.alias).Style(s.Width(s.Fill), s.Height(74), s.Padding(0, 20, 0, 24), s.Gap(24), s.Align(s.Center), s.Radius(16), s.BorderWidth(1), s.BorderColor(widget.Line)).Children(func() {
						widget.Icon("ssh", 20)
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
							ui.Text(h.alias).Style(rowLabel, s.FontWeight(s.Medium))
							ui.Text(h.target).Style(smallText, s.TextColor(faint))
						})
						radioDot(func() bool { return picked.Get() == i }, 14)
					})
				}
			})
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Button("").Label("手动添加").Key("ssh-manual").Style(widget.Plain, rowLabel, s.FontWeight(s.Medium), s.TextColor(secondary), s.Gap(8)).OnClick(func() { manual.Set(true) }).Children(func() { widget.Icon("refresh", 16); ui.Text("手动添加") })
				ui.Spacer()
				ui.Button("添加").Key("ssh-add").Style(primaryDialogButton).Disabled(func() bool { return picked.Get() < 0 }).OnClick(func() {
					h := connectionsHosts[picked.Peek()]
					d.name, d.host = h.alias, h.target
					save(d)
				})
			})
			return
		}
		field("显示名称", "例如 开发机", name)
		field("主机名", "host.com 或 user@host.com", host)
		field("SSH 端口（可选）", "", port)
		ui.Row().Role(ui.RoleTabList).Style(s.Width(s.Fill), s.Padding(4), s.Radius(21), s.Background(groupFill)).Children(func() {
			for i, label := range []string{"默认认证", "私钥认证", "密码认证"} {
				ui.Button(label).Key("ssh-auth-"+label).Role(ui.RoleTab).Checked(func() bool { return auth.Get() == i }).Style(widget.Plain, rowLabel, s.Height(34), s.Grow(1), s.Radius(17), s.TextColor(secondary), s.Checked(s.Background(s.Palette.Background), s.TextColor(widget.Ink), s.FontWeight(s.Medium))).OnClick(func() { auth.Set(i) })
			}
		})
		ui.Dynamic(func() {
			switch auth.Get() {
			case 1:
				field("身份文件路径", "", identity)
			case 2:
				field("远程用户名", "远程服务器上的账号，例如 ubuntu", user)
				field("SSH 密码", "", password)
				checkbox(remember, "记住密码（加密保存）").Style(rowLabel, s.LineHeight(1.5))
			}
		})
		ui.Row().Style(s.Justify(s.End), s.Gap(16), s.Padding(4, 0, 0, 0)).Children(func() {
			ui.Button("取消").Style(actionButton, s.Height(36)).OnClick(cancel)
			ui.Button("保存").Style(primaryDialogButton).Disabled(func() bool {
				n, err := strconv.Atoi(port.Get())
				return strings.TrimSpace(host.Get()) == "" || port.Get() != "" && (err != nil || n < 1 || n > 65535) || auth.Get() == 1 && strings.TrimSpace(identity.Get()) == "" || auth.Get() == 2 && (strings.TrimSpace(user.Get()) == "" || password.Get() == "")
			}).OnClick(func() {
				d.name = strings.TrimSpace(name.Peek())
				d.host = strings.TrimSpace(host.Peek())
				if d.name == "" {
					d.name = d.host
				}
				d.port = port.Peek()
				d.auth = auth.Peek()
				d.user = user.Peek()
				d.identity = identity.Peek()
				save(d)
			})
		})
	})
}
