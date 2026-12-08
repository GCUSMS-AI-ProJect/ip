//go:build windows

package clash

import (
	"context"
	"net"
	"net/http"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	k32          = syscall.NewLazyDLL("kernel32.dll")
	pWaitNamedP  = k32.NewProc("WaitNamedPipeW")
)

type pipeAddr string

func (a pipeAddr) Network() string { return "pipe" }
func (a pipeAddr) String() string  { return string(a) }

type pipeConn struct {
	f    *os.File
	name string
}

func (c *pipeConn) Read(b []byte) (int, error)         { return c.f.Read(b) }
func (c *pipeConn) Write(b []byte) (int, error)        { return c.f.Write(b) }
func (c *pipeConn) Close() error                       { return c.f.Close() }
func (c *pipeConn) LocalAddr() net.Addr                { return pipeAddr(c.name) }
func (c *pipeConn) RemoteAddr() net.Addr               { return pipeAddr(c.name) }
func (c *pipeConn) SetDeadline(t time.Time) error      { return c.f.SetDeadline(t) }
func (c *pipeConn) SetReadDeadline(t time.Time) error  { return c.f.SetReadDeadline(t) }
func (c *pipeConn) SetWriteDeadline(t time.Time) error { return c.f.SetWriteDeadline(t) }

const fileFlagOverlapped = 0x40000000

func dialNamedPipe(pipePath string, timeout time.Duration) (net.Conn, error) {
	p16, err := syscall.UTF16PtrFromString(pipePath)
	if err != nil {
		return nil, err
	}
	ms := uint32(timeout.Milliseconds())
	if ms < 200 {
		ms = 200
	}
	// FILE_FLAG_OVERLAPPED is required so Go's http.Transport can Read & Write concurrently on the pipe
	h, err := syscall.CreateFile(p16, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, fileFlagOverlapped, 0)
	if err != nil {
		_, _, _ = pWaitNamedP.Call(uintptr(unsafe.Pointer(p16)), uintptr(ms))
		h, err = syscall.CreateFile(p16, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, fileFlagOverlapped, 0)
		if err != nil {
			return nil, err
		}
	}
	f := os.NewFile(uintptr(h), pipePath)
	return &pipeConn{f: f, name: pipePath}, nil
}

// NewHTTPClient builds an HTTP client supporting both http:// and Windows Named Pipe (pipe:// or \\.\pipe\...).
func NewHTTPClient(rawBase string, timeout time.Duration) (*http.Client, string) {
	base := strings.TrimRight(strings.TrimSpace(rawBase), "/")
	if strings.HasPrefix(base, "pipe://") || strings.HasPrefix(base, `\\.\pipe\`) {
		pipePath := strings.TrimPrefix(base, "pipe://")
		tr := &http.Transport{
			DisableKeepAlives: true,
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return dialNamedPipe(pipePath, timeout)
			},
		}
		return &http.Client{Transport: tr, Timeout: timeout}, "http://localhost"
	}
	return &http.Client{Timeout: timeout}, base
}

// discoverRuntimeSockets enumerates active Windows Named Pipes belonging to Clash Verge / Mihomo cores.
func discoverRuntimeSockets() []string {
	pattern, err := syscall.UTF16PtrFromString(`\\.\pipe\*`)
	if err != nil {
		return nil
	}
	var fd syscall.Win32finddata
	h, err := syscall.FindFirstFile(pattern, &fd)
	if err != nil {
		return nil
	}
	defer syscall.FindClose(h)

	var out []string
	for {
		name := syscall.UTF16ToString(fd.FileName[:])
		low := strings.ToLower(name)
		if (strings.Contains(low, "verge-mihomo") ||
			strings.Contains(low, "mihomo-party") ||
			strings.Contains(low, "sparkle") ||
			strings.Contains(low, "flclash") ||
			strings.Contains(low, "nyanpasu") ||
			strings.Contains(low, "clash-meta") ||
			strings.HasPrefix(low, "mihomo")) && !strings.Contains(low, "service") {
			out = append(out, `pipe://\\.\pipe\`+name)
		}
		if err := syscall.FindNextFile(h, &fd); err != nil {
			break
		}
	}
	return out
}
