//go:build !windows

// Package winapi wraps the Windows APIs OzeVPN calls directly; on other systems it is a no-op.
package winapi

import (
	"errors"
	"os"
	"os/exec"
)

var ErrCancelled = errors.New("yönetici izni verilmedi")

var errUnsupported = errors.New("yalnız Windows'ta desteklenir")

type Root uintptr

const (
	CurrentUser  Root = 1
	LocalMachine Root = 2
)

type Process struct {
	PID     uint32
	Name    string
	Path    string
	Session uint32
}

func CurrentSession() uint32 { return 0 }

func ParentPID() uint32 { return uint32(os.Getppid()) }

func IsElevated() bool                                { return os.Geteuid() == 0 }
func CurrentUserSID() string                          { return "" }
func MessageBox(title, text string)                   {}
func FlushDNS()                                       {}
func InternetSettingsChanged()                        {}
func SetString(Root, string, string, string) error    { return errUnsupported }
func SetDWORD(Root, string, string, uint32) error     { return errUnsupported }
func DeleteValue(Root, string, string) error          { return nil }
func String(Root, string, string) (string, bool)      { return "", false }
func DWORD(Root, string, string) (uint32, bool)       { return 0, false }
func ProcessesNamed(names ...string) []Process        { return nil }
func Terminate(pid uint32) error                      { return errUnsupported }
func BindToParent(cmd *exec.Cmd) error                { return nil }
func RunAsAdmin(exe string, args []string) error      { return errUnsupported }
func StartUnelevated(exe string, args []string) error { return errUnsupported }
func StartUnelevatedProcess(exe string, args []string) (*os.Process, error) {
	return nil, errUnsupported
}
func InstanceMutexExists(name string) bool            { return false }
func TryInstanceMutex(name string, wait bool) bool    { return true }
func RestrictOwnerOnly(path string, isDir bool) error { return nil }

// Network describes the adapter that carries the IPv4 default route.
type Network struct {
	Interface  string
	Gateway    string
	DNS        []string
	IPv6       bool
	GatewayMAC string
}

func DefaultNetwork() (Network, bool)               { return Network{}, false }
func DefaultRoute() (gateway, id string, err error) { return "", "", nil }
