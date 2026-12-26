//go:build windows

package winapi

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	processTerminate               = 0x0001
	processSetQuota                = 0x0100
	processQueryLimitedInformation = 0x1000
	synchronize                    = 0x00100000
)

// Process is a running process, its lowercase image name, its full image path ("" when it
// could not be read) and the Windows session it runs in.
type Process struct {
	PID     uint32
	Name    string
	Path    string
	Session uint32
}

// CurrentSession returns the Windows session this process runs in.
func CurrentSession() uint32 {
	return sessionOf(uint32(syscall.Getpid()))
}

func sessionOf(pid uint32) uint32 {
	var sid uint32
	if r, _, _ := procProcessIdToSessionId.Call(uintptr(pid), uintptr(unsafe.Pointer(&sid))); r == 0 {
		return ^uint32(0)
	}
	return sid
}

// ProcessesNamed lists running processes whose image name (e.g. "tor.exe") matches one of names,
// case-insensitively.
func ProcessesNamed(names ...string) []Process {
	want := map[string]bool{}
	for _, n := range names {
		want[strings.ToLower(n)] = true
	}
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(snap)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var out []Process
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		name := strings.ToLower(syscall.UTF16ToString(e.ExeFile[:]))
		if !want[name] {
			continue
		}
		out = append(out, Process{PID: e.ProcessID, Name: name, Path: processImagePath(e.ProcessID), Session: sessionOf(e.ProcessID)})
	}
	return out
}

// ParentPID returns the id of the process that started this one (0 when unknown).
func ParentPID() uint32 {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer syscall.CloseHandle(snap)
	self := uint32(syscall.Getpid())
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		if e.ProcessID == self {
			return e.ParentProcessID
		}
	}
	return 0
}

func processImagePath(pid uint32) string {
	h, err := syscall.OpenProcess(processQueryLimitedInformation, false, pid)
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	r, _, _ := procQueryFullImageName.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

// Terminate ends the process with the given id.
func Terminate(pid uint32) error {
	h, err := syscall.OpenProcess(processTerminate, false, pid)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(h)
	return syscall.TerminateProcess(h, 1)
}

// ---- Job object: child processes live and die with OzeVPN ----

type jobBasicLimit struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type ioCounters struct {
	ReadOperationCount, WriteOperationCount, OtherOperationCount uint64
	ReadTransferCount, WriteTransferCount, OtherTransferCount    uint64
}

type jobExtendedLimit struct {
	BasicLimitInformation jobBasicLimit
	IoInfo                ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

var (
	jobOnce   sync.Once
	jobHandle syscall.Handle
)

// childJob returns a job object whose processes Windows kills when OzeVPN's last handle to it
// closes, i.e. when OzeVPN exits for any reason (normal exit, crash, "End task").
func childJob() syscall.Handle {
	jobOnce.Do(func() {
		h, _, _ := procCreateJobObjectW.Call(0, 0)
		if h == 0 {
			return
		}
		const killOnJobClose = 0x2000
		const jobObjectExtendedLimitInformation = 9
		var info jobExtendedLimit
		info.BasicLimitInformation.LimitFlags = killOnJobClose
		r, _, _ := procSetInfoJobObject.Call(h, jobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
		if r == 0 {
			_ = syscall.CloseHandle(syscall.Handle(h))
			return
		}
		jobHandle = syscall.Handle(h) // kept open for the process lifetime on purpose
	})
	return jobHandle
}

// BindToParent puts a started child process into OzeVPN's kill-on-close job, so it never
// outlives OzeVPN. Processes it starts later (Tor's lyrebird) join the job automatically.
func BindToParent(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	job := childJob()
	if job == 0 {
		return fmt.Errorf("iş nesnesi (job object) oluşturulamadı")
	}
	h, err := syscall.OpenProcess(processSetQuota|processTerminate, false, uint32(cmd.Process.Pid))
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(h)
	if r, _, e := procAssignProcToJob.Call(uintptr(job), uintptr(h)); r == 0 {
		return e
	}
	return nil
}

// ---- UAC ----

type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         uintptr
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     uintptr
	lpIDList     uintptr
	lpClass      *uint16
	hkeyClass    uintptr
	dwHotKey     uint32
	hIcon        uintptr
	hProcess     syscall.Handle
}

// RunAsAdmin starts exe with args through the UAC prompt. It returns ErrCancelled when the user
// declines.
func RunAsAdmin(exe string, args []string) error {
	quoted := make([]string, 0, len(args))
	for _, a := range args {
		quoted = append(quoted, syscall.EscapeArg(a))
	}
	const seeMaskNoCloseProcess, seeMaskNoAsync, seeMaskFlagNoUI = 0x40, 0x100, 0x400
	const swShowNormal = 1
	info := shellExecuteInfo{
		fMask:        seeMaskNoCloseProcess | seeMaskNoAsync | seeMaskFlagNoUI,
		lpVerb:       utf16Ptr("runas"),
		lpFile:       utf16Ptr(exe),
		lpParameters: utf16Ptr(strings.Join(quoted, " ")),
		lpDirectory:  utf16Ptr(filepath.Dir(exe)),
		nShow:        swShowNormal,
	}
	info.cbSize = uint32(unsafe.Sizeof(info))
	r, _, e := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		if e == errorCancelled {
			return ErrCancelled
		}
		return e
	}
	if info.hProcess != 0 {
		_ = syscall.CloseHandle(info.hProcess)
	}
	return nil
}

// ---- Unelevated launch ----

// StartUnelevated starts exe with args as the signed-in user without admin rights, using the
// desktop shell's (Explorer's) token. An elevated OzeVPN uses it to open the panel window, so
// the browser never runs as administrator. It fails when there is no shell or when the shell
// belongs to a different user (OzeVPN elevated with another account's credentials).
func StartUnelevated(exe string, args []string) error {
	p, err := StartUnelevatedProcess(exe, args)
	if err == nil {
		_ = p.Release()
	}
	return err
}

// StartUnelevatedProcess is StartUnelevated for a caller that waits for the program or ends it.
func StartUnelevatedProcess(exe string, args []string) (*os.Process, error) {
	hwnd, _, _ := procGetShellWindow.Call()
	if hwnd == 0 {
		return nil, fmt.Errorf("masaüstü kabuğu bulunamadı")
	}
	var pid uint32
	_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return nil, fmt.Errorf("kabuk süreci bulunamadı")
	}
	hProc, err := syscall.OpenProcess(processQueryLimitedInformation, false, pid)
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(hProc)
	var shellTok syscall.Token
	if err := syscall.OpenProcessToken(hProc, syscall.TOKEN_DUPLICATE|syscall.TOKEN_QUERY, &shellTok); err != nil {
		return nil, err
	}
	defer shellTok.Close()
	if own := CurrentUserSID(); own == "" || tokenUserSID(shellTok) != own {
		return nil, fmt.Errorf("kabuk farklı bir kullanıcıya ait")
	}
	const securityImpersonation, tokenPrimary = 2, 1
	access := uint32(syscall.TOKEN_QUERY | syscall.TOKEN_ASSIGN_PRIMARY | syscall.TOKEN_DUPLICATE |
		syscall.TOKEN_ADJUST_DEFAULT | syscall.TOKEN_ADJUST_SESSIONID)
	var tok syscall.Token
	if r, _, e := procDuplicateTokenEx.Call(uintptr(shellTok), uintptr(access), 0, securityImpersonation,
		tokenPrimary, uintptr(unsafe.Pointer(&tok))); r == 0 {
		return nil, e
	}
	defer tok.Close()

	parts := []string{syscall.EscapeArg(exe)}
	for _, a := range args {
		parts = append(parts, syscall.EscapeArg(a))
	}
	cmdLine, err := syscall.UTF16FromString(strings.Join(parts, " "))
	if err != nil {
		return nil, err
	}
	var si syscall.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi syscall.ProcessInformation
	const createUnicodeEnvironment = 0x400
	r, _, e := procCreateProcWToken.Call(uintptr(tok), 0, uintptr(unsafe.Pointer(utf16Ptr(exe))),
		uintptr(unsafe.Pointer(&cmdLine[0])), createUnicodeEnvironment, 0,
		uintptr(unsafe.Pointer(utf16Ptr(filepath.Dir(exe)))), uintptr(unsafe.Pointer(&si)), uintptr(unsafe.Pointer(&pi)))
	if r == 0 {
		return nil, e
	}
	_ = syscall.CloseHandle(pi.Thread)
	// Opened while the creation handle is still held, so the id cannot have been reused.
	defer syscall.CloseHandle(pi.Process)
	return os.FindProcess(int(pi.ProcessId))
}

// ---- Single-instance mutex ----

// InstanceMutexExists reports whether some process holds the named mutex. An instance running
// as administrator shows up as "access denied" to an unelevated caller, which also means it exists.
func InstanceMutexExists(name string) bool {
	h, _, e := procOpenMutexW.Call(synchronize, 0, uintptr(unsafe.Pointer(utf16Ptr(name))))
	if h != 0 {
		_ = syscall.CloseHandle(syscall.Handle(h))
		return true
	}
	return e == errorAccessDenied
}

// TryInstanceMutex takes the named mutex for the rest of the process lifetime. It returns false
// when another process already holds it. With wait, it instead takes the mutex in the background
// as soon as the current holder exits (used by -takeover) and returns true right away.
func TryInstanceMutex(name string, wait bool) bool {
	result := make(chan bool, 1)
	go func() {
		// A mutex is owned by an OS thread: pin this goroutine to its thread for good, so the
		// mutex stays owned until the process exits.
		runtime.LockOSThread()
		h, _, e := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(utf16Ptr(name))))
		if h != 0 && e != errorAlreadyExists {
			result <- true
			select {}
		}
		if !wait {
			if h != 0 {
				_ = syscall.CloseHandle(syscall.Handle(h))
			}
			result <- false
			runtime.UnlockOSThread()
			return
		}
		result <- true
		for {
			if h != 0 {
				ev, _ := syscall.WaitForSingleObject(syscall.Handle(h), syscall.INFINITE)
				const waitAbandoned = 0x80
				if ev == syscall.WAIT_OBJECT_0 || ev == waitAbandoned {
					select {}
				}
				_ = syscall.CloseHandle(syscall.Handle(h))
			}
			// No handle (the holder runs at another privilege level): retry until it is gone.
			time.Sleep(time.Second)
			h, _, e = procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(utf16Ptr(name))))
			if h != 0 && e != errorAlreadyExists {
				select {}
			}
		}
	}()
	return <-result
}

// ---- File permissions ----

// RestrictOwnerOnly replaces the DACL of path with Full Control for SYSTEM, Administrators and
// the current user only, and stops inheritance (what `icacls /inheritance:r /grant:r` did).
func RestrictOwnerOnly(path string, isDir bool) error {
	sid := CurrentUserSID()
	inherit := ""
	if isDir {
		inherit = "OICI"
	}
	sddl := fmt.Sprintf("D:P(A;%[1]s;FA;;;SY)(A;%[1]s;FA;;;BA)", inherit)
	if sid != "" {
		sddl += fmt.Sprintf("(A;%s;FA;;;%s)", inherit, sid)
	}
	var sd uintptr
	if r, _, e := procConvertSDDL.Call(uintptr(unsafe.Pointer(utf16Ptr(sddl))), 1, uintptr(unsafe.Pointer(&sd)), 0); r == 0 {
		return fmt.Errorf("güvenlik tanımı oluşturulamadı: %w", e)
	}
	defer procLocalFree.Call(sd)
	var present, defaulted int32
	var dacl uintptr
	if r, _, e := procGetSDDacl.Call(sd, uintptr(unsafe.Pointer(&present)), uintptr(unsafe.Pointer(&dacl)),
		uintptr(unsafe.Pointer(&defaulted))); r == 0 {
		return fmt.Errorf("DACL okunamadı: %w", e)
	}
	const seFileObject = 1
	const daclSecurityInformation, protectedDacl = 0x4, 0x80000000
	r, _, _ := procSetNamedSecInfoW.Call(uintptr(unsafe.Pointer(utf16Ptr(path))), seFileObject,
		daclSecurityInformation|protectedDacl, 0, 0, dacl, 0)
	if r != 0 {
		return fmt.Errorf("izinler uygulanamadı (%s): %w", path, syscall.Errno(r))
	}
	return nil
}
