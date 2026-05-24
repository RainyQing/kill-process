//go:build windows

package port

import (
	"path/filepath"
	"syscall"
	"unsafe"
)

const (
	th32csSnapProcess              = 0x00000002
	processQueryLimitedInformation = 0x00001000
	errorNoMoreFiles               = syscall.Errno(18)
)

var procQueryFullProcessImageName = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryFullProcessImageNameW")

func getProcessInfo(pid int) ProcessInfo {
	processes, err := snapshotWindowsProcesses()
	if err != nil {
		return ProcessInfo{PID: pid, Name: "unknown"}
	}

	entry, ok := processes[pid]
	if !ok {
		return ProcessInfo{PID: pid, Name: "unknown"}
	}

	name := syscall.UTF16ToString(entry.ExeFile[:])
	cmdline := queryWindowsProcessImagePath(pid)
	if name == "" && cmdline != "" {
		name = filepath.Base(cmdline)
	}
	if name == "" {
		name = "unknown"
	}
	if cmdline == "" {
		cmdline = name
	}

	return ProcessInfo{
		PID:     pid,
		PPID:    int(entry.ParentProcessID),
		Name:    name,
		Cmdline: cmdline,
	}
}

func snapshotWindowsProcesses() (map[int]syscall.ProcessEntry32, error) {
	snapshot, err := syscall.CreateToolhelp32Snapshot(th32csSnapProcess, 0)
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(snapshot)

	processes := make(map[int]syscall.ProcessEntry32)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	err = syscall.Process32First(snapshot, &entry)
	for err == nil {
		processes[int(entry.ProcessID)] = entry
		entry.Size = uint32(unsafe.Sizeof(entry))
		err = syscall.Process32Next(snapshot, &entry)
	}
	if err != nil && err != errorNoMoreFiles {
		return processes, err
	}

	return processes, nil
}

func queryWindowsProcessImagePath(pid int) string {
	handle, err := syscall.OpenProcess(processQueryLimitedInformation, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(handle)

	buf := make([]uint16, 32768)
	size := uint32(len(buf))
	r1, _, _ := procQueryFullProcessImageName.Call(
		uintptr(handle),
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if r1 == 0 {
		return ""
	}

	return syscall.UTF16ToString(buf[:size])
}
