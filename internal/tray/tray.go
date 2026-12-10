//go:build windows

package tray

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"sync"

	"github.com/energye/systray"
)

type Callbacks struct {
	OnShow   func()
	OnToggle func()
	OnSync   func()
	OnWeb    func()
	OnQuit   func()
	Lang     string // "zh" | "en"
}

type Manager struct {
	mu       sync.Mutex
	ready    bool
	mStatus  *systray.MenuItem
	items    map[string]*systray.MenuItem
	lang     string
	iconOK   []byte
	iconWarn []byte
	iconBad  []byte
	iconIdle []byte
}

func NewManager() *Manager {
	m := &Manager{}
	m.iconOK = buildStatusIcon(color.RGBA{34, 197, 94, 255})    // Green
	m.iconWarn = buildStatusIcon(color.RGBA{245, 158, 11, 255}) // Amber
	m.iconBad = buildStatusIcon(color.RGBA{239, 68, 68, 255})   // Red
	m.iconIdle = buildStatusIcon(color.RGBA{56, 189, 248, 255}) // Sky Blue
	return m
}

func (m *Manager) Start(cb Callbacks) {
	go systray.Run(func() {
		systray.SetIcon(m.iconIdle)
		systray.SetTitle("LumaIP")
		systray.SetTooltip(text(cb.Lang, "tooltip"))

		systray.SetOnClick(func(menu systray.IMenu) {
			if cb.OnShow != nil {
				go cb.OnShow()
			} else if cb.OnToggle != nil {
				go cb.OnToggle()
			}
		})
		systray.SetOnDClick(func(menu systray.IMenu) {
			if cb.OnShow != nil {
				go cb.OnShow()
			}
		})
		systray.SetOnRClick(func(menu systray.IMenu) {
			menu.ShowMenu()
		})

		m.mStatus = systray.AddMenuItem(text(cb.Lang, "status"), "")
		m.mStatus.Disable()
		systray.AddSeparator()

		mToggle := systray.AddMenuItem(text(cb.Lang, "toggle"), "")
		mToggle.Click(func() {
			if cb.OnToggle != nil {
				go cb.OnToggle()
			}
		})

		mSync := systray.AddMenuItem(text(cb.Lang, "sync"), "")
		mSync.Click(func() {
			if cb.OnSync != nil {
				cb.OnSync()
			}
		})

		mWeb := systray.AddMenuItem(text(cb.Lang, "web"), "")
		mWeb.Click(func() {
			if cb.OnWeb != nil {
				cb.OnWeb()
			}
		})

		systray.AddSeparator()
		mQuit := systray.AddMenuItem(text(cb.Lang, "quit"), "")
		mQuit.Click(func() {
			if cb.OnQuit != nil {
				cb.OnQuit()
			}
		})

		m.mu.Lock()
		m.items = map[string]*systray.MenuItem{"toggle": mToggle, "sync": mSync, "web": mWeb, "quit": mQuit}
		m.lang = cb.Lang
		m.ready = true
		m.mu.Unlock()
	}, func() {})
}

func (m *Manager) UpdateStatus(grade string, tooltip string, menuLabel string) {
	m.mu.Lock()
	ready := m.ready
	m.mu.Unlock()
	if !ready {
		return
	}
	switch grade {
	case "healthy":
		systray.SetIcon(m.iconOK)
	case "good", "warning":
		systray.SetIcon(m.iconWarn)
	case "high_risk":
		systray.SetIcon(m.iconBad)
	default:
		systray.SetIcon(m.iconIdle)
	}
	if tooltip != "" {
		systray.SetTooltip(tooltip)
	}
	if m.mStatus != nil && menuLabel != "" {
		m.mStatus.SetTitle(menuLabel)
	}
}

func (m *Manager) Quit() {
	systray.Quit()
}

// buildStatusIcon draws a crisp 32x32 rounded crystal-prism icon with a colored status dot.
// Returns ICO bytes on Windows and PNG bytes on macOS/Linux.
func buildStatusIcon(dot color.RGBA) []byte {
	const sz = 32
	img := image.NewRGBA(image.Rect(0, 0, sz, sz))

	bgDark := color.RGBA{18, 28, 56, 255}
	bgBlue := color.RGBA{37, 99, 235, 255}
	prismEdge := color.RGBA{226, 232, 240, 255}
	prismFill := color.RGBA{96, 165, 250, 170}

	for y := 0; y < sz; y++ {
		for x := 0; x < sz; x++ {
			// Rounded square mask (radius 7)
			if isInsideRoundedRect(x, y, 1, 1, sz-2, sz-2, 7) {
				t := float64(x+y) / float64(2*sz)
				r := uint8(float64(bgBlue.R)*(1-t) + float64(bgDark.R)*t)
				g := uint8(float64(bgBlue.G)*(1-t) + float64(bgDark.G)*t)
				b := uint8(float64(bgBlue.B)*(1-t) + float64(bgDark.B)*t)
				img.SetRGBA(x, y, color.RGBA{r, g, b, 255})
			}
		}
	}

	// Draw crystal triangle in center
	for y := 7; y <= 23; y++ {
		halfW := float64(y-7) * 0.56
		cx := 15.5
		left := int(cx - halfW)
		right := int(cx + halfW)
		for x := left; x <= right; x++ {
			if x == left || x == right || y == 23 {
				img.SetRGBA(x, y, prismEdge)
			} else {
				img.SetRGBA(x, y, prismFill)
			}
		}
	}

	// Draw status indicator dot at bottom-right (radius 5 with dark ring)
	cx, cy := 25, 25
	for y := cy - 6; y <= cy+6; y++ {
		for x := cx - 6; x <= cx+6; x++ {
			if x < 0 || y < 0 || x >= sz || y >= sz {
				continue
			}
			d2 := (x-cx)*(x-cx) + (y-cy)*(y-cy)
			if d2 <= 20 {
				img.SetRGBA(x, y, dot)
			} else if d2 <= 32 {
				img.SetRGBA(x, y, color.RGBA{15, 23, 42, 255})
			}
		}
	}

	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, img)
	if runtime.GOOS != "windows" {
		return pngBuf.Bytes()
	}

	// Wrap PNG inside a standard Windows ICO container (Vista+ supports PNG-in-ICO natively)
	pngBytes := pngBuf.Bytes()
	var ico bytes.Buffer
	_ = binary.Write(&ico, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // type: ICO
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // count: 1
	ico.WriteByte(byte(sz))                                // width
	ico.WriteByte(byte(sz))                                // height
	ico.WriteByte(0)                                       // color palette
	ico.WriteByte(0)                                       // reserved
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // color planes
	_ = binary.Write(&ico, binary.LittleEndian, uint16(32))
	_ = binary.Write(&ico, binary.LittleEndian, uint32(len(pngBytes)))
	_ = binary.Write(&ico, binary.LittleEndian, uint32(22)) // offset (6 + 16)
	ico.Write(pngBytes)
	return ico.Bytes()
}

func isInsideRoundedRect(x, y, x0, y0, x1, y1, r int) bool {
	if x < x0 || x > x1 || y < y0 || y > y1 {
		return false
	}
	cx, cy := x, y
	if x < x0+r {
		cx = x0 + r
	} else if x > x1-r {
		cx = x1 - r
	}
	if y < y0+r {
		cy = y0 + r
	} else if y > y1-r {
		cy = y1 - r
	}
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= r*r
}

var trayText = map[string]map[string]string{ // key -> lang -> text
	"tooltip": {"zh": "LumaIP · 代理安全伴侣", "zh-TW": "LumaIP · 代理安全夥伴", "en": "LumaIP · Proxy safety companion", "ja": "LumaIP · プロキシ安全コンパニオン", "ko": "LumaIP · 프록시 보안 도우미"},
	"status":  {"zh": "正在检测网络环境...", "zh-TW": "正在檢測網路環境...", "en": "Checking network...", "ja": "ネットワークを確認中...", "ko": "네트워크 확인 중..."},
	"toggle":  {"zh": "显示 / 隐藏面板", "zh-TW": "顯示 / 隱藏面板", "en": "Show / Hide Panel", "ja": "パネルを表示 / 非表示", "ko": "패널 표시 / 숨기기"},
	"sync":    {"zh": "立即同步检测", "zh-TW": "立即同步檢測", "en": "Check Now", "ja": "今すぐチェック", "ko": "지금 검사"},
	"web":     {"zh": "打开 LumaIP 网页版", "zh-TW": "開啟 LumaIP 網頁版", "en": "Open LumaIP Web", "ja": "LumaIP Web を開く", "ko": "LumaIP 웹 열기"},
	"quit":    {"zh": "退出 LumaIP", "zh-TW": "結束 LumaIP", "en": "Quit LumaIP", "ja": "LumaIP を終了", "ko": "LumaIP 종료"},
}

func text(lang, key string) string {
	if s := trayText[key][lang]; s != "" {
		return s
	}
	return trayText[key]["zh"]
}

// SetLanguage re-titles the tray menu after the UI language changes.
func (m *Manager) SetLanguage(lang string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.ready || lang == m.lang {
		return
	}
	m.lang = lang
	for key, item := range m.items {
		item.SetTitle(text(lang, key))
	}
}
