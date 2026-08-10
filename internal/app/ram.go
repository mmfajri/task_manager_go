package app

import (
	"task_manager_go/internal/ui"
	"unsafe"
)

type memoryStatusEx struct {
	dwLength                uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

var (
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

func getMemoryStatus() (memoryStatusEx, error) {
	var st memoryStatusEx
	st.dwLength = uint32(unsafe.Sizeof(st))

	ret, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&st)))
	if ret == 0 {
		return st, err
	}
	return st, nil
}

func RAMRun() ui.RamResult {
	st, err := getMemoryStatus()
	if err != nil || st.ullTotalPhys == 0 {
		return ui.RamResult{}
	}

	return ui.RamResult{
		UsagePercent: float64(st.dwMemoryLoad),
		UsedBytes:    st.ullTotalPhys - st.ullAvailPhys,
		TotalBytes:   st.ullTotalPhys,
	}

}
