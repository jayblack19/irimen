//go:build windows

package main

import (
	"encoding/base64"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const isWindows = true

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

func openPath(p string) {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", p)
	// the browser / player must outlive the app
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x01000000} // CREATE_BREAKAWAY_FROM_JOB
	cmd.Start()
}

// ---- keep the PC awake while broadcasting ----

var (
	kernel32                    = syscall.NewLazyDLL("kernel32.dll")
	procSetThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
	awakeStop                   chan struct{}
)

const (
	esContinuous     = 0x80000000
	esSystemRequired = 0x00000001
)

func preventSleep() {
	if awakeStop != nil {
		return
	}
	awakeStop = make(chan struct{})
	stop := awakeStop
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		procSetThreadExecutionState.Call(uintptr(esContinuous | esSystemRequired))
		<-stop
		procSetThreadExecutionState.Call(uintptr(esContinuous))
	}()
}

func allowSleep() {
	if awakeStop != nil {
		close(awakeStop)
		awakeStop = nil
	}
}

// ---- DPAPI: the stream key is encrypted for this Windows user only ----

var (
	crypt32                = syscall.NewLazyDLL("crypt32.dll")
	procCryptProtectData   = crypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = crypt32.NewProc("CryptUnprotectData")
	procLocalFree          = kernel32.NewProc("LocalFree")
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

func newBlob(d []byte) *dataBlob {
	if len(d) == 0 {
		return &dataBlob{}
	}
	return &dataBlob{cbData: uint32(len(d)), pbData: &d[0]}
}

func (b *dataBlob) bytes() []byte {
	out := make([]byte, b.cbData)
	copy(out, unsafe.Slice(b.pbData, b.cbData))
	return out
}

func protect(s string) (string, error) {
	var out dataBlob
	in := newBlob([]byte(s))
	r, _, err := procCryptProtectData.Call(uintptr(unsafe.Pointer(in)), 0, 0, 0, 0, 0x1, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return "", err
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	return "dpapi:" + base64.StdEncoding.EncodeToString(out.bytes()), nil
}

func unprotect(s string) (string, error) {
	if !strings.HasPrefix(s, "dpapi:") {
		return "", errors.New("neznámý formát klíče")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, "dpapi:"))
	if err != nil {
		return "", err
	}
	var out dataBlob
	in := newBlob(raw)
	r, _, err := procCryptUnprotectData.Call(uintptr(unsafe.Pointer(in)), 0, 0, 0, 0, 0x1, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return "", err
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	return string(out.bytes()), nil
}

// ---- native pickers (PowerShell + WinForms, always on top) ----

func pick(kind, title string) (string, error) {
	title = strings.ReplaceAll(title, "'", "")
	var ps string
	head := `[Console]::OutputEncoding=[Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms; $o=New-Object System.Windows.Forms.Form -Property @{TopMost=$true;ShowInTaskbar=$false;WindowState='Minimized'}; $o.Show(); $o.Activate(); `
	switch kind {
	case "folder":
		ps = head + `$d=New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description='` + title + `'; $d.ShowNewFolderButton=$true; if($d.ShowDialog($o) -eq 'OK'){ $d.SelectedPath }`
	case "video":
		ps = head + `$d=New-Object System.Windows.Forms.OpenFileDialog; $d.Title='` + title + `'; $d.Filter='Video (*.mp4;*.mov;*.mkv;*.webm)|*.mp4;*.mov;*.mkv;*.webm'; if($d.ShowDialog($o) -eq 'OK'){ $d.FileName }`
	default:
		return "", errors.New("neznámý výběr")
	}
	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-ExecutionPolicy", "Bypass", "-Command", ps)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// ---- child processes die with the app (no orphaned ffmpeg after an update) ----

var (
	procCreateJobObject          = kernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObject  = kernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObject = kernel32.NewProc("AssignProcessToJobObject")
	procGetCurrentProcess        = kernel32.NewProc("GetCurrentProcess")
)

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
	Basic                 jobBasicLimit
	IoInfo                ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

func killChildrenWithApp() {
	job, _, _ := procCreateJobObject.Call(0, 0)
	if job == 0 {
		return
	}
	var info jobExtendedLimit
	info.Basic.LimitFlags = 0x2000 | 0x800 // KILL_ON_JOB_CLOSE | BREAKAWAY_OK
	r, _, _ := procSetInformationJobObject.Call(job, 9, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
	if r == 0 {
		return
	}
	self, _, _ := procGetCurrentProcess.Call()
	procAssignProcessToJobObject.Call(job, self)
	// the handle stays open for the life of the app; when the app ends
	// (even killed by the installer), Windows closes it and ends ffmpeg too
}

// ---- leftovers from an earlier run ----

const killStaleFFmpegPS = `Get-CimInstance Win32_Process -Filter "Name='ffmpeg.exe'" | Where-Object { $_.CommandLine -like '*GypsiVibeRadio*' -or $_.ExecutablePath -like '*GypsiVibeRadio*' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }`

// killStaleFFmpeg ends ffmpeg processes an older copy of the app left
// running (they keep sending to YouTube and block the new stream).
func killStaleFFmpeg() {
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", killStaleFFmpegPS)
	hideWindow(cmd)
	cmd.Run()
}

// adoptSandboxData: when the app was set up from inside a packaged app
// (for example a remote helper running in the Claude desktop app), Windows
// kept its settings in that app's private copy of AppData. A normal start
// (Start menu, after a reboot) would not see them, so copy them over.
func adoptSandboxData(dst string) {
	matches, _ := filepath.Glob(filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages", "*", "LocalCache", "Roaming", appName, "config.json"))
	var src string
	var srcInfo os.FileInfo
	for _, m := range matches {
		if fi, err := os.Stat(m); err == nil && (srcInfo == nil || fi.ModTime().After(srcInfo.ModTime())) {
			src, srcInfo = m, fi
		}
	}
	if src == "" {
		return
	}
	dstCfg := filepath.Join(dst, "config.json")
	if fi, err := os.Stat(dstCfg); err == nil {
		if os.SameFile(fi, srcInfo) || !srcInfo.ModTime().After(fi.ModTime().Add(2*time.Second)) {
			return
		}
	}
	srcDir := filepath.Dir(src)
	copyFile(src, dstCfg)
	copyFile(filepath.Join(srcDir, "historie.txt"), filepath.Join(dst, "historie.txt"))
	vids, _ := filepath.Glob(filepath.Join(srcDir, "cache", "*.mp4"))
	for _, v := range vids {
		t := filepath.Join(dst, "cache", filepath.Base(v))
		if _, err := os.Stat(t); err != nil {
			os.MkdirAll(filepath.Dir(t), 0o755)
			copyFile(v, t)
		}
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".kopie"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	out.Close()
	return os.Rename(tmp, dst)
}
