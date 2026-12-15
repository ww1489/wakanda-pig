package widget

import "github.com/egoist/mygo/ui"

// svg parses an icon drawn on a 24-unit grid with a 1.5-unit stroke of the
// text color.
func svg(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var icons = map[string]*ui.SVG{
	"download":    svg(`<path d="M12 3v12m-5-5 5 5 5-5M4 15v4a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4"/>`),
	"refresh":     svg(`<path d="M20 4v6h-6M4 20v-6h6M4 9a8.5 8.5 0 0 1 15.5-1L20 10M4 14l.5 2A8.5 8.5 0 0 0 20 15"/>`),
	"up":          svg(`<path d="m6 15 6-6 6 6"/>`),
	"more":        svg(`<circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/>`),
	"plus":        svg(`<path d="M12 5v14M5 12h14"/>`),
	"new":         svg(`<circle cx="12" cy="12" r="9"/><path d="M12 8v8M8 12h8"/>`),
	"sidebar":     svg(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16"/>`),
	"panel":       svg(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16"/>`),
	"search":      svg(`<circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 4 4"/>`),
	"apps":        svg(`<rect x="3" y="13" width="8" height="8" rx="2"/><rect x="13" y="13" width="8" height="8" rx="2"/><path d="M7 3v6M4 6h6m7-3 4 4-4 4-4-4z"/>`),
	"plugins":     svg(`<rect x="3" y="11" width="10" height="10" rx="1"/><rect x="11" y="3" width="10" height="10" rx="1"/><path d="M3 7h4M7 3v8m10 6v4h-4"/>`),
	"clock":       svg(`<circle cx="12" cy="12" r="9"/><path d="M12 6v6l4 2"/>`),
	"space":       svg(`<path d="M3 7h7l2-3h6l3 4-2 11H5zM3 7l3 4h5l2-3h8M9 13v3m6-4v4"/>`),
	"grid":        svg(`<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>`),
	"remote":      svg(`<rect x="6" y="2" width="12" height="20" rx="2"/><path d="m12 6-3 6h6l-3 6"/>`),
	"laptop":      svg(`<rect x="4" y="4" width="16" height="12" rx="1"/><path d="m4 16-2 4h20l-2-4"/>`),
	"ssh":         svg(`<rect x="4" y="4" width="16" height="12" rx="3"/><path d="M10 9v2m4-2v2M8 20h8"/>`),
	"chat":        svg(`<path d="M20 12a8 8 0 0 1-11.5 7.2L4 20l1-4.2A8 8 0 1 1 20 12"/>`),
	"folder-plus": svg(`<path d="M12 19H3V5h7l2 3h9v5M18 15v6m-3-3h6"/>`),
	"folder-x":    svg(`<path d="M12 19H3V5h7l2 3h9v5m-5.5 3.5 5 5m0-5-5 5"/>`),
	"cloud":       svg(`<path d="M6 18a4 4 0 0 1-1-8 7 7 0 0 1 13-2 5 5 0 0 1 0 10z"/>`),
	"cloud-plus":  svg(`<path d="M6 18a4 4 0 0 1-1-8 7 7 0 0 1 13-2 5 5 0 0 1 0 10zM12 10v6m-3-3h6"/>`),
	"folder":      svg(`<path d="M3 19V5h7l2 3h9v11z"/>`),
	"folder-open": svg(`<path d="M3 18V5h7l2 3h7v3M3 19l3-8h16l-3 8z"/>`),
	"crop":        svg(`<path d="M7 3v14h14M3 7h14v14"/>`),
	"shield":      svg(`<path d="m12 2 8 4v6c0 5-5 8-8 10-3-2-8-5-8-10V6zM12 7v8m0 3h.01"/>`),
	"chevron":     svg(`<path d="m8 10 4 4 4-4"/>`),
	// chevron-down is MiniMax Code's select chevron, its 16-unit
	// "M12 6L8 10L4 6" at a 1-unit stroke when drawn at 16 px.
	"chevron-down": svg(`<path d="M18 9l-6 6-6-6"/>`),
	"mic":          svg(`<rect x="9" y="2" width="6" height="13" rx="3"/><path d="M5 10v2a7 7 0 0 0 14 0v-2M12 19v3m-3 0h6"/>`),
	"send":         svg(`<path d="M12 20V4m-6 6 6-6 6 6"/>`),
	"bell":         svg(`<path d="M18 8a6 6 0 0 0-12 0c0 8-3 8-3 10h18c0-2-3-2-3-10M10 21h4"/>`),
	"upgrade":      svg(`<circle cx="12" cy="12" r="9"/><path d="m12 6 2 4 4 2-4 2-2 4-2-4-4-2 4-2z"/>`),
	"check":        svg(`<path d="m5 12 4 5L19 5"/>`),
	"right":        svg(`<path d="m9 5 7 7-7 7"/>`),
	"paperclip":    svg(`<path d="m8 13 7-7a3 3 0 0 1 4 4L10 19a5 5 0 0 1-7-7l9-9M6 15l8-8"/>`),
	"files":        svg(`<path d="M9 3h8l4 4v13H9zM17 3v5h4M5 6H3v16h13v-2M12 12h6m-6 4h4"/>`),
	"skill":        svg(`<path d="M8 3h12v16H8a3 3 0 0 1-3-3V5a2 2 0 0 0-4 0v3h4M8 19h13a2 2 0 0 1-2 3H8a3 3 0 0 1-3-3M11 7h6m-6 4h6"/>`),
	"target":       svg(`<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="5"/><path d="M12 3v9l6-6"/>`),
	"plan":         svg(`<path d="m3 5 2 2 3-4m-5 9 2 2 3-4m-5 9 2 2 3-4M11 5h10m-10 7h10m-10 7h10"/>`),
	"globe":        svg(`<circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/>`),
	"file":         svg(`<path d="M6 2h8l5 5v15H6zM14 2v6h5M9 12h7m-7 4h7"/>`),
	"terminal":     svg(`<rect x="3" y="4" width="18" height="16" rx="3"/><path d="m7 9 3 3-3 3m6 0h4"/>`),
	"info":         svg(`<circle cx="12" cy="12" r="9"/><path d="M12 11v6m0-10h.01"/>`),
	"pin":          svg(`<path d="m16 3 5 5-4 1-3 4v4l-3-3-6 6 6-6-3-3h4l4-3z"/>`),
	"trash":        svg(`<path d="M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7m4-7v7"/>`),
	"settings":     svg(`<path d="m12 2 9 5v10l-9 5-9-5V7z"/><circle cx="12" cy="12" r="3"/>`),
	"appearance":   svg(`<circle cx="12" cy="12" r="5"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l2 2m10 10 2 2M5 19l2-2M17 7l2-2"/>`),
	"keyboard":     svg(`<rect x="2" y="5" width="20" height="14" rx="2"/><path d="M5 9h1m3 0h1m3 0h1m3 0h1M5 12h1m3 0h1m3 0h1m3 0h1M7 16h10"/>`),
	"book":         svg(`<path d="M12 5C8 2 5 3 2 4v15c4-1 7-1 10 2 3-3 6-3 10-2V4c-3-1-6-2-10 1v16"/>`),
	"plug":         svg(`<path d="M8 2v5m8-5v5M5 7h14v5a7 7 0 0 1-14 0zm7 12v3"/>`),
	"robot":        svg(`<rect x="4" y="7" width="16" height="13" rx="3"/><path d="M12 3v4M1 12h3m16 0h3M8 12h1m6 0h1m-8 4h8"/>`),
	"cpu":          svg(`<rect x="6" y="6" width="12" height="12" rx="2"/><rect x="9" y="9" width="6" height="6" rx="1"/><path d="M9 3v3m6-3v3M9 18v3m6-3v3M3 9h3m-3 6h3m12-6h3m-3 6h3"/>`),
	"anchor":       svg(`<circle cx="12" cy="4" r="2"/><path d="M12 6v16M7 10h10M3 15v3a9 9 0 0 0 18 0v-3M1 17l2-2 2 2m14 0 2-2 2 2"/>`),
	"chart":        svg(`<path d="M3 3v18h18M7 16v-5m5 5V6m5 10V9"/>`),
	"user":         svg(`<circle cx="12" cy="12" r="9"/><circle cx="12" cy="9" r="3"/><path d="M6 19c0-7 12-7 12 0"/>`),
	"code":         svg(`<path d="m8 6-6 6 6 6m8-12 6 6-6 6M14 3l-4 18"/>`),
	"tree":         svg(`<circle cx="12" cy="4" r="2"/><circle cx="5" cy="20" r="2"/><circle cx="19" cy="20" r="2"/><path d="M12 6v6M5 18v-6h14v6"/>`),
	"archive":      svg(`<path d="M4 8v13h16V8M2 3h20v5H2zM9 12h6"/>`),
	"back":         svg(`<path d="m10 5-7 7 7 7M3 12h18"/>`),
	"gift":         svg(`<path d="M3 10h18v11H3zM2 6h20v4H2zM12 6v15M12 6C4 7 5 0 8 2zm0 0c8 1 7-6 4-4z"/>`),
	"headphones":   svg(`<path d="M3 13v-1a9 9 0 0 1 18 0v7c0 3-4 3-7 3M3 12h4v7H3zm14 0h4v7h-4z"/>`),
	"logout":       svg(`<path d="M9 3H3v18h6m5-15 6 6-6 6M8 12h12"/>`),
	"image":        svg(`<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8" cy="8" r="1.5"/><path d="m3 17 6-6 4 4 4-6 4 5"/>`),
	"minimize":     svg(`<path d="M6 12h12"/>`),
	"maximize":     svg(`<rect x="6" y="6" width="12" height="12"/>`),
	"close":        svg(`<path d="m6 6 12 12M6 18 18 6"/>`),
	"link":         svg(`<path d="M10 14a4 4 0 0 0 6 0l3-3a4 4 0 0 0-6-6l-1 1m2 4a4 4 0 0 0-6 0l-3 3a4 4 0 0 0 6 6l1-1"/>`),
	"external":     svg(`<path d="M8 16 17 7M9 7h8v8"/>`),
	"clear":        svg(`<circle cx="12" cy="12" r="9"/><path d="m9 9 6 6m0-6-6 6"/>`),
	"share":        svg(`<path d="M12 15V3m-4 4 4-4 4 4M5 11v9h14v-9"/>`),
	"edit":         svg(`<path d="M4 20h4L19 9l-4-4L4 16zM13 7l4 4"/>`),
	"phone":        svg(`<rect x="6" y="2" width="12" height="20" rx="2"/><path d="M11 18h2"/>`),
	"package":      svg(`<path d="m12 3 8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9"/>`),
	// caret-down is Ant Design's filled DownOutlined, the chevron of
	// MiniMax Code's searchable selects.
	"caret-down": ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="64 64 896 896" fill="currentColor"><path d="M884 256h-75c-5.1 0-9.9 2.5-12.9 6.6L512 654.2 227.9 262.6c-3-4.1-7.8-6.6-12.9-6.6h-75c-6.5 0-10.3 7.4-6.5 12.7l352.6 486.1c12.8 17.6 39 17.6 51.7 0l352.6-486.1c3.9-5.3.1-12.7-6.4-12.7z"/></svg>`)),
}

// NewIcon parses an icon drawn like the named ones, for an icon only one
// view uses.
func NewIcon(body string) *ui.SVG { return svg(body) }
