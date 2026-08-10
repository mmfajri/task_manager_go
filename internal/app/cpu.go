package app

import (
	"fmt"
	"syscall"
	"task_manager_go/internal/ui"
	"time"
	"unsafe"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetSystemTimes = kernel32.NewProc("GetSystemTimes")
)

func filetimeToUint64(ft ui.Filetime) uint64 {
	return (uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime))
}

func getSystemTimes() (idle, kernel, user uint64, err error) {
	var idleFT, kernelFT, userFT ui.Filetime

	ret, _, callErr := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&idleFT)),
		uintptr(unsafe.Pointer(&kernelFT)),
		uintptr(unsafe.Pointer(&userFT)),
	)

	if ret == 0 {
		return 0, 0, 0, callErr
	}

	return filetimeToUint64(idleFT), filetimeToUint64(kernelFT), filetimeToUint64(userFT), nil
}

func sampleCPUPercent(interval time.Duration) (float64, error) {
	idle1, kernel1, user1, err := getSystemTimes()
	if err != nil {
		return 0, err
	}

	time.Sleep(interval)

	idle2, kernel2, user2, err := getSystemTimes()
	if err != nil {
		return 0, err
	}

	idleDelta := idle2 - idle1
	kernelDelta := kernel2 - kernel1
	userDelta := user2 - user1

	totalDelta := kernelDelta + userDelta
	if totalDelta == 0 {
		return 0, nil
	}

	// Windows kernel time includes idle time
	busyDelta := totalDelta - idleDelta
	percent := (float64(busyDelta) / float64(totalDelta)) * 100.0

	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	return percent, nil

}

func CPURun() float64 {

	p, err := sampleCPUPercent(500 * time.Millisecond)
	if err != nil {
		fmt.Println("CPU sample error:", err)
		time.Sleep(500 * time.Millisecond)
		return 0.0
	}
	return p

}
