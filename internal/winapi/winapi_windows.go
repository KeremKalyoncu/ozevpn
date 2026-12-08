//go:build windows

// Package winapi wraps the few Windows APIs OzeVPN calls directly. Each call here used to start a
// hidden reg.exe, net.exe, icacls.exe, ipconfig.exe or PowerShell process; calling the API keeps
// the process list clean, is much faster, and avoids the "hidden PowerShell" pattern that
// antivirus heuristics flag.
package winapi

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

func systemDir() string {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	return filepath.Join(root, "System32")
}

// systemDLL loads a DLL by its absolute System32 path, so a planted copy next to the exe (for
// example in Downloads) is never picked up. KnownDLLs (kernel32, user32, advapi32, shell32) are
// safe by name, but the absolute path costs nothing.
func systemDLL(name string) *syscall.LazyDLL {
	return syscall.NewLazyDLL(filepath.Join(systemDir(), name))
}

var (
	advapi32 = systemDLL("advapi32.dll")
	kernel32 = systemDLL("kernel32.dll")
	shell32  = systemDLL("shell32.dll")
	user32   = systemDLL("user32.dll")
	wininet  = systemDLL("wininet.dll")
	dnsapi   = systemDLL("dnsapi.dll")

	procRegSetValueExW   = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW  = advapi32.NewProc("RegDeleteValueW")
	procRegCreateKeyExW  = advapi32.NewProc("RegCreateKeyExW")
	procDuplicateTokenEx = advapi32.NewProc("DuplicateTokenEx")
	procCreateProcWToken = advapi32.NewProc("CreateProcessWithTokenW")
	procConvertSDDL      = advapi32.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
	procGetSDDacl        = advapi32.NewProc("GetSecurityDescriptorDacl")
	procSetNamedSecInfoW = advapi32.NewProc("SetNamedSecurityInfoW")

	procQueryFullImageName   = kernel32.NewProc("QueryFullProcessImageNameW")
	procCreateJobObjectW     = kernel32.NewProc("CreateJobObjectW")
	procSetInfoJobObject     = kernel32.NewProc("SetInformationJobObject")
	procAssignProcToJob      = kernel32.NewProc("AssignProcessToJobObject")
	procCreateMutexW         = kernel32.NewProc("CreateMutexW")
	procOpenMutexW           = kernel32.NewProc("OpenMutexW")
	procLocalFree            = kernel32.NewProc("LocalFree")
	procProcessIdToSessionId = kernel32.NewProc("ProcessIdToSessionId")

	procShellExecuteExW = shell32.NewProc("ShellExecuteExW")

	procMessageBoxW              = user32.NewProc("MessageBoxW")
	procGetShellWindow           = user32.NewProc("GetShellWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")

	procInternetSetOptionW = wininet.NewProc("InternetSetOptionW")

	procDnsFlushResolverCache = dnsapi.NewProc("DnsFlushResolverCache")
)

const (
	errorFileNotFound  = syscall.Errno(2)
	errorAccessDenied  = syscall.Errno(5)
	errorAlreadyExists = syscall.Errno(183)
	errorCancelled     = syscall.Errno(1223)
)

// ErrCancelled is returned by RunAsAdmin when the user answers "No" to the UAC prompt.
var ErrCancelled = errors.New("yönetici izni verilmedi")

// IsElevated reports whether this process runs with a full (elevated) administrator token. It
// reads the token directly; the former `net session` check needed the Server service and
// reported "not admin" on systems where that service is disabled.
func IsElevated() bool {
	tok, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer tok.Close()
	var elevated, n uint32
	const tokenElevation = 20
	if err := syscall.GetTokenInformation(tok, tokenElevation, (*byte)(unsafe.Pointer(&elevated)), 4, &n); err != nil {
		return false
	}
	return elevated != 0
}

// CurrentUserSID returns the SID of the user this process runs as ("" when unknown).
func CurrentUserSID() string {
	tok, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return ""
	}
	defer tok.Close()
	return tokenUserSID(tok)
}

func tokenUserSID(tok syscall.Token) string {
	u, err := tok.GetTokenUser()
	if err != nil {
		return ""
	}
	s, err := u.User.Sid.String()
	if err != nil {
		return ""
	}
	return s
}

func utf16Ptr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		// Only fails on an embedded NUL, which none of the callers pass.
		return nil
	}
	return p
}

// MessageBox shows a modal warning box (used before exiting when no admin rights were given).
func MessageBox(title, text string) {
	const mbOK, mbIconWarning, mbSetForeground, mbTopmost = 0x0, 0x30, 0x10000, 0x40000
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16Ptr(text))), uintptr(unsafe.Pointer(utf16Ptr(title))),
		mbOK|mbIconWarning|mbSetForeground|mbTopmost)
}

// FlushDNS clears the Windows DNS client cache (what `ipconfig /flushdns` does).
func FlushDNS() {
	if procDnsFlushResolverCache.Find() == nil {
		_, _, _ = procDnsFlushResolverCache.Call()
	}
}

// InternetSettingsChanged tells WinINET users (browsers, apps using the system proxy) that the
// proxy settings in the registry changed, so they apply them now instead of on their next start.
func InternetSettingsChanged() {
	if procInternetSetOptionW.Find() != nil {
		return
	}
	const optSettingsChanged, optRefresh = 39, 37
	_, _, _ = procInternetSetOptionW.Call(0, optSettingsChanged, 0, 0)
	_, _, _ = procInternetSetOptionW.Call(0, optRefresh, 0, 0)
}
