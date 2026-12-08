package installer

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"ozevpn/internal/procutil"
	"ozevpn/internal/updater"
	"ozevpn/internal/winapi"
)

// OzeVPN runs only as administrator. Two Task Scheduler tasks give it that without a UAC prompt
// after the first approval (or after OzeVPN-Setup.exe, which runs elevated anyway):
//
//	\OzeVPN         at logon, "-silent -autoconnect"   (only when "start with Windows" is on)
//	\OzeVPN Launch  no trigger, "-no-browser"          (always; an unelevated OzeVPN.exe starts it)
//
// Both run a binary in an admin-protected folder (Program Files), so an unprivileged process
// cannot swap the program a highest-privilege task starts.
const (
	ElevatedTaskName = "OzeVPN"
	LaunchTaskName   = "OzeVPN Launch"
)

// SetupAppID is the Inno Setup AppId of OzeVPN-Setup.exe (packaging/inno/OzeVPN.iss); its
// uninstall entry is ...\Uninstall\{SetupAppID}_is1.
const SetupAppID = "{8E42958D-9F68-4C07-A958-CB20C1194C12}"

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// SetupInstalled reports whether exe was installed by OzeVPN-Setup.exe: the installer leaves its
// uninstaller next to the exe. Such installs keep their location, and the installer owns the
// shortcuts, so the app neither copies itself elsewhere nor rewrites them.
func SetupInstalled(exe string) bool {
	if strings.TrimSpace(exe) == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(filepath.Dir(exe), "unins000.exe"))
	return err == nil
}

// SyncSetupVersion keeps the version shown under Settings > Apps current after a one-click
// update replaced the exe of an installer-managed install. HKLM needs elevation.
func SyncSetupVersion(exe, version string) {
	if runtime.GOOS != "windows" || !SetupInstalled(exe) {
		return
	}
	v := strings.TrimPrefix(strings.TrimSpace(version), "v")
	if v == "" {
		return
	}
	key := `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + SetupAppID + "_is1"
	for _, root := range []winapi.Root{winapi.LocalMachine, winapi.CurrentUser} {
		cur, ok := winapi.String(root, key, "DisplayVersion")
		if !ok || cur == v {
			continue
		}
		_ = winapi.SetString(root, key, "DisplayVersion", v)
	}
}

type Status struct {
	ResidentEnabled     bool   `json:"resident_enabled"`
	ElevatedTaskEnabled bool   `json:"elevated_task_enabled"`
	LaunchTaskEnabled   bool   `json:"launch_task_enabled"`
	InstallPath         string `json:"install_path"`
	ElevatedInstallPath string `json:"elevated_install_path"`
	CurrentExe          string `json:"current_exe"`
	StartupCommand      string `json:"startup_command"`
}

func localDataDir() string {
	return filepath.Dir(DefaultInstallPath())
}

func DefaultInstallPath() string {
	localApp := os.Getenv("LOCALAPPDATA")
	if localApp == "" {
		home, _ := os.UserHomeDir()
		localApp = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(localApp, "OzeVPN", "ozevpn.exe")
}

// ElevatedInstallPath returns the Administrator-protected install target under %ProgramFiles%\OzeVPN
// so a highest-privilege scheduled task cannot be tampered with by unprivileged user processes.
func ElevatedInstallPath() string {
	pf := strings.TrimSpace(os.Getenv("ProgramFiles"))
	if pf == "" {
		pf = `C:\Program Files`
	}
	return filepath.Join(pf, "OzeVPN", "OzeVPN.exe")
}

// IsUnderProgramFiles reports whether dir resides inside %ProgramFiles% or %ProgramFiles(x86)%.
func IsUnderProgramFiles(dir string) bool {
	if runtime.GOOS != "windows" || strings.TrimSpace(dir) == "" {
		return false
	}
	cleanDir := strings.ToLower(filepath.Clean(dir))
	for _, envName := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		root := strings.TrimSpace(os.Getenv(envName))
		if root == "" {
			continue
		}
		cleanRoot := strings.ToLower(filepath.Clean(root))
		if cleanDir == cleanRoot || strings.HasPrefix(cleanDir, cleanRoot+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

func schtasks(args ...string) ([]byte, error) {
	cmd := exec.Command(procutil.System32("schtasks.exe"), args...)
	procutil.HideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("%w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func parseTaskQueryOutput(out string) bool {
	return strings.Contains(strings.ToLower(out), `\ozevpn`)
}

// taskCache remembers schtasks /Query answers briefly: the panel polls the install status, and
// each query spawns schtasks.exe. Creating or deleting a task here clears it (forgetTasks).
var (
	taskCacheMu sync.Mutex
	taskCache   = map[string]taskCacheEntry{}
)

type taskCacheEntry struct {
	exists bool
	at     time.Time
}

const taskCacheTTL = time.Minute

func forgetTasks() {
	taskCacheMu.Lock()
	clear(taskCache)
	taskCacheMu.Unlock()
}

func taskExists(name string) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	taskCacheMu.Lock()
	e, ok := taskCache[name]
	taskCacheMu.Unlock()
	if ok && time.Since(e.at) < taskCacheTTL {
		return e.exists
	}
	out, err := schtasks("/Query", "/TN", name, "/FO", "LIST")
	exists := err == nil && parseTaskQueryOutput(string(out))
	taskCacheMu.Lock()
	taskCache[name] = taskCacheEntry{exists: exists, at: time.Now()}
	taskCacheMu.Unlock()
	return exists
}

// deleteTask removes a scheduled task and clears the query cache.
func deleteTask(name string) {
	_, _ = schtasks("/Delete", "/TN", name, "/F")
	forgetTasks()
}

func GetStatus() Status {
	exe, _ := os.Executable()
	st := Status{
		InstallPath:         DefaultInstallPath(),
		ElevatedInstallPath: ElevatedInstallPath(),
		CurrentExe:          exe,
	}
	if runtime.GOOS != "windows" {
		return st
	}
	st.LaunchTaskEnabled = taskExists(LaunchTaskName)
	if taskExists(ElevatedTaskName) {
		st.ElevatedTaskEnabled = true
		st.ResidentEnabled = true
		st.StartupCommand = fmt.Sprintf(`Görev Zamanlayıcı (\%s · yönetici, tüm sistem modu)`, ElevatedTaskName)
	}
	return st
}

// ---- Task XML ----

func xmlText(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// taskXML builds a Task Scheduler definition that runs exe with args as userSID at the highest
// run level. Priority 4 is normal process priority (schtasks' default, 7, starts the VPN at
// below-normal priority). With logon, it starts at that user's sign-in; otherwise only on demand.
func taskXML(exe, args, userSID string, logon bool) string {
	trigger := ""
	if logon {
		trigger = fmt.Sprintf(`  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
      <UserId>%s</UserId>
    </LogonTrigger>
  </Triggers>
`, xmlText(userSID))
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Author>OzeVPN</Author>
    <Description>OzeVPN'i onay sormadan yönetici (tüm sistem) modunda başlatır.</Description>
  </RegistrationInfo>
%s  <Principals>
    <Principal id="Author">
      <UserId>%s</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>HighestAvailable</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>false</Hidden>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>4</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>%s</Arguments>
      <WorkingDirectory>%s</WorkingDirectory>
    </Exec>
  </Actions>
</Task>
`, trigger, xmlText(userSID), xmlText(exe), xmlText(args), xmlText(filepath.Dir(exe)))
}

// utf16LE encodes s as UTF-16 little endian with a byte-order mark, the encoding schtasks
// expects for a task XML that declares encoding="UTF-16".
func utf16LE(s string) []byte {
	u := utf16.Encode([]rune(s))
	out := make([]byte, 2+2*len(u))
	out[0], out[1] = 0xFF, 0xFE
	for i, c := range u {
		binary.LittleEndian.PutUint16(out[2+2*i:], c)
	}
	return out
}

// createTask registers (or replaces) a task. The XML is written next to the protected exe
// (Program Files): a file in %TEMP% could be rewritten by an unprivileged process between
// writing and schtasks reading it, which would run that process's command elevated.
func createTask(name, exe, args string, logon bool) error {
	sid := winapi.CurrentUserSID()
	if sid == "" {
		return errors.New("kullanıcı kimliği (SID) okunamadı")
	}
	xmlPath := filepath.Join(filepath.Dir(exe), ".task-"+strings.ReplaceAll(name, " ", "-")+".xml")
	if err := os.WriteFile(xmlPath, utf16LE(taskXML(exe, args, sid, logon)), 0600); err != nil {
		return fmt.Errorf("görev tanımı yazılamadı: %w", err)
	}
	defer os.Remove(xmlPath)
	defer forgetTasks()
	if _, err := schtasks("/Create", "/TN", name, "/XML", xmlPath, "/F"); err != nil {
		return fmt.Errorf("zamanlanmış görev (%s) oluşturulamadı: %w", name, err)
	}
	return nil
}

// ---- Protected binary & launch task ----

func fileDigest(p string) (string, int64, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), n, nil
}

// protectedExe returns the admin-protected binary the tasks should start: the running exe when
// it already lives under Program Files (Setup install), otherwise a copy of it at
// ElevatedInstallPath (refreshed when the running exe differs).
func protectedExe() (string, error) {
	src, err := os.Executable()
	if err != nil {
		return "", err
	}
	if IsUnderProgramFiles(filepath.Dir(src)) {
		return src, nil
	}
	dst := ElevatedInstallPath()
	if strings.EqualFold(filepath.Clean(src), filepath.Clean(dst)) {
		return dst, nil
	}
	srcSum, _, err := fileDigest(src)
	if err != nil {
		return "", err
	}
	if dstSum, _, err := fileDigest(dst); err == nil && dstSum == srcSum {
		return dst, nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return "", fmt.Errorf("kurulum klasörü (Program Files) oluşturulamadı: %w", err)
	}
	if err := copyFile(src, dst); err != nil {
		return "", fmt.Errorf("uygulama dosyası Program Files içine kopyalanamadı: %w", err)
	}
	return dst, nil
}

// AppVersion is the running OzeVPN version (set by main). The launch marker records it.
var AppVersion = ""

// launchMarkerPath records the version and binary the launch task starts. An unelevated
// OzeVPN.exe reads it: the same or an older version starts the task (the installed copy runs);
// a newer download asks for UAC once so it becomes the installed copy. A path-based check would
// flip between a portable exe and its Program Files copy and prompt on every other launch.
func launchMarkerPath() string {
	return filepath.Join(localDataDir(), "launch_task_exe")
}

func readLaunchMarker() (version, target string) {
	raw, err := os.ReadFile(launchMarkerPath())
	if err != nil {
		return "", ""
	}
	lines := strings.SplitN(strings.TrimSpace(string(raw)), "\n", 2)
	if len(lines) != 2 {
		return "", ""
	}
	return strings.TrimSpace(lines[0]), strings.TrimSpace(lines[1])
}

func writeLaunchMarker(version, target string) {
	_ = os.MkdirAll(localDataDir(), 0700)
	_ = os.WriteFile(launchMarkerPath(), []byte(version+"\n"+target+"\n"), 0600)
}

// LaunchTaskTargets reports whether an unelevated OzeVPN of version should start the launch task
// instead of asking for UAC: the task exists and starts the same or a newer version.
func LaunchTaskTargets(version string) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	installed, target := readLaunchMarker()
	if installed == "" || target == "" || updater.CompareVersions(version, installed) > 0 {
		return false
	}
	return taskExists(LaunchTaskName)
}

// RunLaunchTask starts the on-demand task, i.e. OzeVPN elevated without a UAC prompt.
func RunLaunchTask() error {
	_, err := schtasks("/Run", "/TN", LaunchTaskName)
	return err
}

// EnsureLaunchTask makes sure the on-demand launch task exists and starts the protected copy of
// the running exe, migrates a legacy HKCU Run entry to the logon task, and points an existing
// logon task at the same binary. An older exe never replaces a newer installed copy. Elevated only.
func EnsureLaunchTask() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	if !winapi.IsElevated() {
		return errors.New("yönetici izni gerekli")
	}
	src, err := os.Executable()
	if err != nil {
		return err
	}
	dst := src
	if !IsUnderProgramFiles(filepath.Dir(src)) {
		dst = ElevatedInstallPath()
	}
	installed, target := readLaunchMarker()
	sameTarget := strings.EqualFold(filepath.Clean(target), filepath.Clean(dst))
	exists := taskExists(LaunchTaskName)
	cmp := updater.CompareVersions(AppVersion, installed)
	changed := false
	switch {
	case exists && sameTarget && cmp < 0 && src != dst:
		// A newer version is installed; this older portable copy must not overwrite it.
	case exists && sameTarget && cmp == 0:
		if src != dst {
			if _, err := protectedExe(); err != nil { // same version: keep the copy identical
				return err
			}
		}
	default:
		if _, err := protectedExe(); err != nil {
			return err
		}
		if err := createTask(LaunchTaskName, dst, "-no-browser", false); err != nil {
			return err
		}
		writeLaunchMarker(AppVersion, dst)
		changed = true
	}

	// Versions before 6.3 started at logon through HKCU Run (unelevated). That would now raise a
	// UAC prompt at every sign-in, so move the entry to the logon task.
	if _, legacy := winapi.String(winapi.CurrentUser, runKey, "OzeVPN"); legacy {
		_ = winapi.DeleteValue(winapi.CurrentUser, runKey, "OzeVPN")
		return createTask(ElevatedTaskName, dst, "-silent -autoconnect", true)
	}
	if changed && taskExists(ElevatedTaskName) {
		// Also rewrites a logon task made by schtasks /Create before 6.3 (below-normal priority).
		return createTask(ElevatedTaskName, dst, "-silent -autoconnect", true)
	}
	return nil
}

// EnableElevatedResident registers the logon task so Windows sign-in starts OzeVPN elevated and
// connected, and makes sure the launch task exists. Elevated only.
func EnableElevatedResident() (Status, error) {
	if runtime.GOOS != "windows" {
		return GetStatus(), nil
	}
	if !winapi.IsElevated() {
		return GetStatus(), fmt.Errorf("açılışta başlatma için yönetici (UAC) onayı gereklidir")
	}
	srcExe, err := os.Executable()
	if err != nil {
		return GetStatus(), err
	}
	dstExe, err := protectedExe()
	if err != nil {
		return GetStatus(), err
	}
	// Migrate portable ozevpn.json to %LOCALAPPDATA%\OzeVPN if it does not exist there yet
	migrateConfigToLocalAppData(filepath.Dir(srcExe))

	if err := createTask(ElevatedTaskName, dstExe, "-silent -autoconnect", true); err != nil {
		return GetStatus(), err
	}
	_ = winapi.DeleteValue(winapi.CurrentUser, runKey, "OzeVPN")
	if err := EnsureLaunchTask(); err != nil {
		return GetStatus(), err
	}

	// An installer-managed install owns its shortcuts, also when it lives outside Program Files and
	// the tasks therefore run the protected copy made above.
	if !SetupInstalled(dstExe) && !SetupInstalled(srcExe) {
		createDesktopShortcut(dstExe)
	}
	return GetStatus(), nil
}

// EnableResident turns on "start with Windows". OzeVPN always runs elevated, so this is the
// logon task; without elevation it fails instead of falling back to an unelevated Run entry.
func EnableResident() (Status, error) {
	return EnableElevatedResident()
}

// DisableResident turns "start with Windows" off: it removes the logon task (and a legacy HKCU
// Run entry). The launch task stays, so opening OzeVPN still needs no UAC prompt.
func DisableResident() (Status, error) {
	if runtime.GOOS != "windows" {
		return GetStatus(), nil
	}
	_ = winapi.DeleteValue(winapi.CurrentUser, runKey, "OzeVPN")
	if taskExists(ElevatedTaskName) {
		deleteTask(ElevatedTaskName)
	}
	return GetStatus(), nil
}

// Uninstall cleanly removes both scheduled tasks, the legacy Run entry, the shortcuts the app
// created, the user-local data directory (%LOCALAPPDATA%\OzeVPN) and the protected copy.
func Uninstall(extraPaths ...string) error {
	_, _ = DisableResident()
	if runtime.GOOS == "windows" {
		if taskExists(LaunchTaskName) {
			deleteTask(LaunchTaskName)
		}
		ps := `
$desktop = [Environment]::GetFolderPath('Desktop')
$programs = [Environment]::GetFolderPath('Programs')
foreach ($lnk in @((Join-Path $desktop 'OzeVPN.lnk'), (Join-Path $programs 'OzeVPN.lnk'))) {
  if (Test-Path $lnk) { Remove-Item $lnk -Force -ErrorAction SilentlyContinue }
}
`
		_, _ = runPS(ps)
		// %LOCALAPPDATA%\OzeVPN only holds OzeVPN's own data: settings, session token, WARP keys
		// (warp_wg.json), runtime, panel profile. Remove all of it; files in use stay behind.
		_ = os.RemoveAll(localDataDir())
		// The protected copy of a portable install and its runtime (Setup's uninstaller removes
		// its own {app} folder).
		pfDir := filepath.Dir(ElevatedInstallPath())
		_ = os.RemoveAll(filepath.Join(pfDir, "runtime"))
		_ = os.Remove(ElevatedInstallPath())
		_ = os.Remove(pfDir)
	}
	for _, p := range extraPaths {
		if strings.TrimSpace(p) != "" {
			_ = os.Remove(p)
		}
	}
	return nil
}

func migrateConfigToLocalAppData(srcDir string) {
	localDir := localDataDir()
	dstCfg := filepath.Join(localDir, "ozevpn.json")
	if _, err := os.Stat(dstCfg); err == nil {
		return
	}
	srcCfg := filepath.Join(srcDir, "ozevpn.json")
	if strings.EqualFold(filepath.Clean(srcCfg), filepath.Clean(dstCfg)) {
		return
	}
	if _, err := os.Stat(srcCfg); err == nil {
		_ = os.MkdirAll(localDir, 0700)
		_ = copyFile(srcCfg, dstCfg)
	}
}

func createDesktopShortcut(targetExe string) {
	ps := fmt.Sprintf(`
$ws = New-Object -ComObject WScript.Shell
$targets = @(
  (Join-Path ([Environment]::GetFolderPath('Desktop')) 'OzeVPN.lnk'),
  (Join-Path ([Environment]::GetFolderPath('Programs')) 'OzeVPN.lnk')
)
foreach ($lnk in $targets) {
  $sc = $ws.CreateShortcut($lnk)
  $sc.TargetPath = '%s'
  $sc.WorkingDirectory = '%s'
  $sc.IconLocation = '%s,0'
  $sc.Description = 'OzeVPN - Anadolu Vaşağı | Engelsiz ve Hızlı İnternet'
  $sc.Save()
}
`, escapePS(targetExe), escapePS(filepath.Dir(targetExe)), escapePS(targetExe))
	_, _ = runPS(ps)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func escapePS(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func runPS(script string) (string, error) {
	cmd := exec.Command(procutil.PowerShell(), "-NoProfile", "-NonInteractive", "-Command", script)
	procutil.HideWindow(cmd)
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out.String(), nil
}
