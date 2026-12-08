//go:build !windows

package hotkey

type Listener struct{}

func Start(onTrigger func()) *Listener { return &Listener{} }

func (l *Listener) Stop() {}
