package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

// settingsPage is a settings page under the navigation: an optional info
// icon after the title, optional controls right of the title, and the
// content below them.
type settingsPage struct {
	info    string // tooltip of the info icon; no icon when empty
	actions func()
	body    func()
}

// The look of the MiniMax Code settings pages: centred sections, each a
// heading over a grouped card of rows.
var (
	// groupFill is MiniMax's bg_grouped_tertiary, #F5F5F5 over white.
	groupFill  = widget.Ink.Alpha(.043)
	groupStyle = s.Of(s.Width(s.Fill), s.Padding(4), s.Radius(16), s.Background(groupFill))
	// secondary is MiniMax's text_default_secondary, #666666 over white.
	secondary  = widget.Ink.Alpha(.66)
	rowLabel   = s.Of(widget.FontSize(14), s.LineHeight(20.0/14))
	rowCaption = s.Of(widget.FontSize(12), s.LineHeight(16.0/12), s.TextColor(secondary))
	// smallText is MiniMax's desktop-text-ui-small, 13 px.
	smallText    = s.Of(widget.FontSize(13), s.LineHeight(18.0/13))
	grayButton   = s.Of(widget.Plain, s.Height(28), s.Padding(0, 12), s.Gap(4), s.Radius(8), s.NoShrink(true), widget.FontSize(13), s.Background(s.Palette.SurfaceHover), s.Hover(s.Background(s.Palette.SurfacePressed)))
	dangerButton = s.Of(grayButton, s.Background(s.Palette.Danger.Alpha(.1)), s.TextColor(s.Palette.Danger), s.Hover(s.Background(s.Palette.Danger.Alpha(.16))), s.Pressed(s.Background(s.Palette.Danger.Alpha(.22))))
	// dangerAction is the red action right of a page title, such as 删除全部.
	dangerAction = s.Of(dangerButton, s.Height(30), widget.FontSize(14), s.Disabled(s.Opacity(.6)))
	// dialogButton is a footer button of a confirmation dialog.
	dialogButton = s.Of(grayButton, s.Height(36), s.Width(80), s.Radius(10), widget.FontSize(14), s.FontWeight(s.Medium))
	// redButton is MiniMax's red dialog button, #EF4D3E.
	redButton    = s.Of(dialogButton, s.Background(s.Hex("#EF4D3E")), s.TextColor(s.Hex("#FFFFFF")), s.Hover(s.Background(s.Hex("#EF4D3E").Mix(s.Hex("#000000"), .08))))
	segmentStyle = s.Of(widget.Plain, s.Height(28), s.Padding(0, 10), s.Radius(8), s.NoShrink(true), widget.FontSize(13))
	// faint is MiniMax's icon_default_tertiary, about #ADADAD over white.
	faint = widget.Ink.Alpha(.35)
	// borderDefault is MiniMax's border_default, #E0E0E0 over a #F5F5F5
	// card.
	borderDefault = widget.Ink.Alpha(.09)
	// actionButton is MiniMax's 30 px settings button, at least 70 wide:
	// a 5 % ink wash that darkens and greys its label on hover, its label
	// faint when disabled.
	actionButton = s.Of(widget.Plain, s.Height(30), s.MinWidth(70), s.Padding(0, 12), s.Radius(8), s.NoShrink(true), widget.FontSize(14), s.FontWeight(s.Medium),
		s.Background(widget.Ink.Alpha(.05)), s.Hover(s.Background(widget.Ink.Alpha(.09)), s.TextColor(widget.Ink.Alpha(.53))), s.Disabled(s.TextColor(faint)))
	// selectStyle is MiniMax's select, #E9E9E9 over a #F5F5F5 card, its
	// 16 px chevron 8 px from the right edge.
	selectStyle = s.Of(s.Padding(0, 8, 0, 12), s.Gap(4), s.Radius(8), widget.FontSize(13), s.Background(widget.Ink.Alpha(.05)), s.Hover(s.Background(widget.Ink.Alpha(.08))))
)

// settingChoice is the dropdown of a settings row: a gray pill as wide
// as its choice.
func settingChoice[T comparable](label, key string, value *ui.Signal[T], choices []choice[T]) {
	selectMenu(label, key, value.Get, choices, value.Set)
}

// overlay is MiniMax's light utility_overlay, #00000040, its dialog mask.
var overlay = s.RGBA(0, 0, 0, .25)

// softShadow is the faint shadow of MiniMax's compact dialogs, measured
// live as a 1..20 px fade from #BABABA to #BEBEBE on the mask.
var softShadow = s.Shadow(s.BoxShadow{Blur: 48, Spread: -12, Color: widget.Ink.Alpha(.12)})

// dialogLook is MyGo's own dialog panel, which the pages' panels restyle.
var dialogLook = s.Of(s.MinWidth(280), s.MaxWidth(560), s.Padding(20), s.Gap(12), s.Radius(12),
	s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Shadow(s.BoxShadow{Y: 12, Blur: 40, Color: s.RGBA(0, 0, 0, .25)}))

// modal is ui.Dialog under MiniMax's mask, which starts below the 40 px
// title bar: the bar stays clear, and the panel centres in the window
// below it, 4 px high as MiniMax's does.
func modal(open *ui.Signal[bool], fn func(panel ui.Element)) {
	size := ui.Current().Size()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Padding(40, 24, 8, 24), s.Dynamic(func() s.Attr {
			at := 40 / max(size.Get().Height, 41)
			return ui.GradientFill(ui.LinearGradient{From: s.Transparent, To: overlay, Angle: 180, Start: at, End: at})
		}))
		panel.Style(dialogLook)
		fn(panel)
	})
}

// modalFor is ui.DialogFor under modal's mask: it shows while item holds
// a value but its zero value, made from the value it opened with, and a
// dismissal sets item back to its zero value.
func modalFor[T comparable](item *ui.Signal[T], fn func(v T, panel ui.Element)) {
	var zero T
	open := ui.NewSignal(false)
	ui.Watch(item.Get, func(v, _ T) { open.Set(v != zero) })
	ui.Watch(open.Get, func(on, _ bool) {
		if !on {
			item.Set(zero)
		}
	})
	modal(open, func(panel ui.Element) { fn(item.Peek(), panel) })
}

// confirmDialog is MiniMax's shared confirmation: 480 wide, 24 in and
// 20 round with neither edge nor shadow, a 20 px title with a 30 px
// close button in the corner, the message 16 under it, and 32 under that
// cancel left of the action in red. Measured live, 181 tall.
func confirmDialog(panel ui.Element, title, message, action string, cancel, confirm func()) {
	panel.Label(title).Style(s.Width(480), s.MaxWidth(480), s.Padding(24), s.Gap(0), s.Radius(20), s.BorderWidth(0), s.Shadow(s.BoxShadow{}))
	ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Gap(8), s.Align(s.Start)).Children(func() {
		ui.Text(title).Style(widget.FontSize(20), s.LineHeight(28.0/20), s.LetterSpacing(-.36), s.FontWeight(s.Medium), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		dialogClose(30, 20, cancel)
	})
	ui.Text(message).Style(rowLabel, s.TextColor(secondary), s.MarginTop(16), s.MarginBottom(32))
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(16)).Children(func() {
		ui.Button("取消").Style(dialogButton, s.Background(widget.Ink.Alpha(.05))).OnClick(cancel)
		ui.Button(action).Label("确认" + action).Style(redButton).OnClick(confirm)
	})
}

// compactDialog is the compact variant of confirmDialog: 20 in, an 18
// px semibold title with a 26 px close button, a soft shadow, then the
// buttons actions makes 24 under the message.
func compactDialog(panel ui.Element, title, message string, close, actions func()) {
	panel.Label(title).Style(s.Width(480), s.MaxWidth(480), s.Padding(20), s.Gap(0), s.Radius(20), s.BorderWidth(0), softShadow)
	ui.Row().Style(s.Width(s.Fill), s.Height(26), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(widget.FontSize(18), s.LineHeight(26.0/18), s.FontWeight(s.Semibold), s.Grow(1))
		dialogClose(26, 18, close)
	})
	ui.Text(message).Style(rowLabel, s.TextColor(secondary), s.MaxLines(2), s.MarginTop(16), s.MarginBottom(24))
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(16)).Children(actions)
}

// dialogClose is the × in a dialog's corner, size square with an icon
// iconSize wide, faint until hovered. It has no tooltip: the dialog
// focuses it as it opens, which would show one.
func dialogClose(size, iconSize float32, close func()) ui.Element {
	return ui.Button("").Label("关闭").Style(widget.Plain, s.Width(size), s.Height(size), s.Radius(8), s.NoShrink(true), s.TextColor(faint), s.Hover(s.Background(widget.Ink.Alpha(.05)), s.TextColor(widget.Ink))).OnClick(close).Children(func() { widget.Icon("close", iconSize) })
}

// scrollPage scrolls body in a column centred under the title, at most
// maxWidth wide, its children gap apart.
func scrollPage(key string, maxWidth, gap float32, body func()) {
	ui.ScrollView().Key(key).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(24, 32, 32, 32)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(maxWidth), s.Gap(gap)).Children(body)
		})
	})
}

// section is a heading over its content, 10 px apart. trailing draws
// controls at the right of the heading, nil for none.
func section(title, info string, trailing func(), body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		sectionHeading(title, info, s.Medium, trailing)
		body()
	})
}

// sectionHeading is the title of a section, indented 16 px like the rows
// below it, with trailing flush with the right edge of the card. Its
// 14 px text sits on MiniMax's 21 px desktop-text-ui-body-strong line.
func sectionHeading(title, info string, weight s.Weight, trailing func()) {
	ui.Row().Style(s.Padding(0, 0, 0, 16), s.Gap(4), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(rowLabel, s.LineHeight(1.5), s.FontWeight(weight))
		if info != "" {
			infoTip(info)
		}
		if trailing != nil {
			ui.Spacer()
			trailing()
		}
	})
}

// group is a grouped card of rows with a hairline between neighbours.
func group(rows ...func()) ui.Element {
	return hairlineGroup(widget.Line, rows...)
}

// hairlineGroup is group with hairlines of the given colour.
func hairlineGroup(line s.Color, rows ...func()) ui.Element {
	return ui.Column().Style(groupStyle).Children(func() {
		for i, row := range rows {
			if i > 0 {
				ui.Box().Style(s.Width(s.Fill), s.Padding(6, 12), s.NoShrink(true)).AccessHidden(true).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(line))
				})
			}
			row()
		}
	})
}

// settingRow is a row of a group: MiniMax's 13 px desktop-text-ui-small
// label over its caption on the left and action, nil for none, on the
// right, padded py-2 pl-3 pr-2 inside the card's 4 px. style overrides
// the padding or sets a fixed height.
func settingRow(label, description string, action func(), style ...s.Attr) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(8, 8, 8, 12), s.Gap(24), s.Radius(12), s.Align(s.Center), s.Of(style...)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(label).Style(smallText)
			if description != "" {
				ui.Text(description).Style(rowCaption, s.MaxLines(2))
			}
		})
		if action != nil {
			ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(action)
		}
	})
}

// toggle is MiniMax's 40 by 20 settings switch whose pill knob slides to
// the end when on.
func toggle(label, key string, on *ui.Signal[bool]) ui.Element {
	return switchOf(label, key, on, 40, 20, 5, 18)
}

// compactToggle is MiniMax's 32 by 16 mavis-compact-switch of lists and
// cards, its knob 14 by 8.
func compactToggle(label, key string, on *ui.Signal[bool]) ui.Element {
	return switchOf(label, key, on, 32, 16, 4, 14)
}

// switchOf is a w by h switch with a knob knobW wide, pad px in from
// the edges. The off track is MiniMax's #E0E0E0 over a #F5F5F5 card.
func switchOf(label, key string, on *ui.Signal[bool], w, h, pad, knobW float32) ui.Element {
	return ui.SwitchBase(on).Label(label).Key(key).FocusRing(false).Style(
		s.Width(w), s.Height(h), s.NoShrink(true), s.Padding(pad), s.Radius(h/2), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(widget.Ink.Alpha(.1)),
		s.When(on.Get, s.Background(s.Palette.Accent), s.Justify(s.End)),
	).Children(func() {
		ui.Box().Style(s.Width(knobW), s.Height(h-2*pad), s.Radius((h-2*pad)/2), s.Background(s.Hex("#FFFFFF"))).AccessHidden(true)
	})
}

// radioDot is a size px radio circle: a faint ring, or a thick accent
// ring around a white centre while on.
func radioDot(on func() bool, size float32) {
	ui.Box().AccessHidden(true).Style(s.Width(size), s.Height(size), s.Radius(size/2), s.NoShrink(true), s.BorderWidth(1), s.BorderColor(faint), s.Background(s.Hex("#FFFFFF")),
		s.When(on, s.BorderWidth(size*5/16), s.BorderColor(s.Palette.Accent)))
}

// checkbox is MiniMax's check box: a 14 px box with a gray rim, then
// blue with a white tick while checked, 10 left of its label.
func checkbox(value *ui.Signal[bool], label string) ui.Element {
	return ui.CheckboxBase(value).Label(label).Group().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Box().AccessHidden(true).Style(s.Width(14), s.Height(14), s.Radius(4), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(1.5), s.BorderColor(widget.Ink.Alpha(.2)), s.TextColor(s.Transparent), s.GroupHover(s.BorderColor(s.Palette.Accent)),
			s.When(value.Get, s.BorderWidth(0), s.Background(s.Palette.Accent), s.TextColor(s.Hex("#FFFFFF")))).Children(func() { widget.Icon("check", 10) })
		ui.Text(label)
	})
}

// infoTip is the small info icon that explains its neighbour in a tooltip.
func infoTip(tip string) {
	ui.Box().Label(tip).Tooltip(tip).Style(s.NoShrink(true), s.TextColor(faint)).Children(func() { widget.Icon("info", 16) })
}

// searchField is a bordered search input with a leading magnifier.
func searchField(value *ui.Signal[string], placeholder, key string) ui.Element {
	return ui.Row().Style(s.Height(30), s.Padding(0, 10), s.Gap(6), s.Radius(10), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(widget.Line), s.TextColor(widget.Muted)).Children(func() {
		widget.Icon("search", 14)
		ui.TextInput(value).Placeholder(placeholder).Label(placeholder).Key(key).Style(s.Grow(1), s.MinWidth(0), s.Height(28), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), widget.FontSize(13), s.TextColor(widget.Ink))
	})
}

// segments is a row of pill tabs, the chosen one filled.
func segments(selected *ui.Signal[int], key string, labels ...string) {
	ui.Row().Role(ui.RoleTabList).Style(s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		for i, label := range labels {
			chosen := func() bool { return selected.Get() == i }
			ui.Button("").Role(ui.RoleTab).Checked(chosen).Label(label).Key(key+"-"+label).Style(segmentStyle, s.When(chosen, s.Background(s.Palette.SurfaceHover), s.FontWeight(s.Medium))).OnClick(func() { selected.Set(i) }).Children(func() {
				ui.Text(label)
			})
		}
	})
}
