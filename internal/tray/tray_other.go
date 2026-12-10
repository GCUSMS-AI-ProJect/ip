//go:build !windows

package tray

type Callbacks struct {
	OnShow   func()
	OnToggle func()
	OnSync   func()
	OnWeb    func()
	OnQuit   func()
	Lang     string
}

type Manager struct{}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Start(cb Callbacks) {}

func (m *Manager) UpdateStatus(grade string, tooltip string, menuLabel string) {}

func (m *Manager) Quit() {}

func (m *Manager) SetLanguage(lang string) {}
