//go:build windows

package main

import (
	"os/exec"
	"strings"
	"syscall"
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

func selectInExplorer(p string) {
	cmd := exec.Command("explorer.exe", "/select,", p)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x01000000}
	cmd.Start()
}

// pickVideo shows the normal Windows "Open" dialog (PowerShell + WinForms, always on top).
func pickVideo(title, startDir string) (string, error) {
	q := func(s string) string { return strings.ReplaceAll(s, "'", "''") }
	ps := `[Console]::OutputEncoding=[Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms; ` +
		`$o=New-Object System.Windows.Forms.Form -Property @{TopMost=$true;ShowInTaskbar=$false;WindowState='Minimized'}; $o.Show(); $o.Activate(); ` +
		`$d=New-Object System.Windows.Forms.OpenFileDialog; $d.Title='` + q(title) + `'; ` +
		`$d.Filter='Video (*.mp4;*.mov;*.mkv;*.webm;*.m4v)|*.mp4;*.mov;*.mkv;*.webm;*.m4v'; `
	if startDir != "" && startDir != "." {
		ps += `$d.InitialDirectory='` + q(startDir) + `'; `
	} else {
		ps += `$d.InitialDirectory=[Environment]::GetFolderPath('MyVideos'); `
	}
	ps += `if($d.ShowDialog($o) -eq 'OK'){ $d.FileName }`
	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-ExecutionPolicy", "Bypass", "-Command", ps)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// ---- child processes (ffmpeg) die with the app ----

var (
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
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
