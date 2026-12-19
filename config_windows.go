//go:build windows

package main

import (
	"strconv"
	"syscall"
	"unsafe"
)

var (
	advapi32            = syscall.NewLazyDLL("advapi32.dll")
	procRegCreateKeyExW = advapi32.NewProc("RegCreateKeyExW")
	procRegOpenKeyExW   = advapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueEx = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueEx   = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey     = advapi32.NewProc("RegCloseKey")
)

const (
	hkeyCurrentUser = uintptr(0x80000001)
	keyRead         = 0x20019
	keyWrite        = 0x20006
	regSZ           = 1
	regSubKey       = `Software\HematiScreensaver`
)

func LoadConfig() Config {
	cfg := DefaultConfig()
	subKey, err := syscall.UTF16PtrFromString(regSubKey)
	if err != nil {
		return cfg
	}
	var hKey uintptr
	r0, _, _ := procRegOpenKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(subKey)),
		0,
		keyRead,
		uintptr(unsafe.Pointer(&hKey)),
	)
	if r0 != 0 {
		return cfg
	}
	defer procRegCloseKey.Call(hKey)

	if v, ok := regReadString(hKey, "Effect"); ok && v != "" {
		cfg.Effect = v
	}
	if v, ok := regReadString(hKey, "Theme"); ok && v != "" {
		cfg.Theme = v
	}
	if v, ok := regReadString(hKey, "Speed"); ok && v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0.3 && f <= 3.0 {
			cfg.Speed = f
		}
	}
	if v, ok := regReadString(hKey, "ShowLabel"); ok {
		cfg.ShowLabel = (v == "1" || v == "true")
	}
	return cfg
}

func SaveConfig(cfg Config) error {
	subKey, err := syscall.UTF16PtrFromString(regSubKey)
	if err != nil {
		return err
	}
	var hKey uintptr
	var disp uint32
	r0, _, _ := procRegCreateKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(subKey)),
		0,
		0,
		0,
		keyWrite,
		0,
		uintptr(unsafe.Pointer(&hKey)),
		uintptr(unsafe.Pointer(&disp)),
	)
	if r0 != 0 {
		return syscall.Errno(r0)
	}
	defer procRegCloseKey.Call(hKey)

	regWriteString(hKey, "Effect", cfg.Effect)
	regWriteString(hKey, "Theme", cfg.Theme)
	regWriteString(hKey, "Speed", strconv.FormatFloat(cfg.Speed, 'f', 2, 64))
	if cfg.ShowLabel {
		regWriteString(hKey, "ShowLabel", "1")
	} else {
		regWriteString(hKey, "ShowLabel", "0")
	}
	return nil
}

func regReadString(hKey uintptr, name string) (string, bool) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return "", false
	}
	var typ uint32
	var buf [256]uint16
	size := uint32(len(buf) * 2)
	r0, _, _ := procRegQueryValueEx.Call(
		hKey,
		uintptr(unsafe.Pointer(namePtr)),
		0,
		uintptr(unsafe.Pointer(&typ)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if r0 != 0 || typ != regSZ {
		return "", false
	}
	return syscall.UTF16ToString(buf[:]), true
}

func regWriteString(hKey uintptr, name, value string) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return
	}
	valUTF16, err := syscall.UTF16FromString(value)
	if err != nil {
		return
	}
	procRegSetValueEx.Call(
		hKey,
		uintptr(unsafe.Pointer(namePtr)),
		0,
		regSZ,
		uintptr(unsafe.Pointer(&valUTF16[0])),
		uintptr(len(valUTF16)*2),
	)
}
