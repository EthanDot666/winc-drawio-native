//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func appearanceReparse(info os.FileInfo) bool {
	if v, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return v.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
	}
	return false
}
func systemAppearance() string {
	key, e := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	if e != nil {
		return ""
	}
	var h syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, key, 0, syscall.KEY_QUERY_VALUE, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	name, _ := syscall.UTF16PtrFromString("AppsUseLightTheme")
	var v uint32
	var typ uint32
	n := uint32(4)
	if syscall.RegQueryValueEx(h, name, nil, &typ, (*byte)(unsafe.Pointer(&v)), &n) != nil || typ != syscall.REG_DWORD || n != 4 {
		return ""
	}
	if v == 0 {
		return "dark"
	}
	return "light"
}
func matchingFontPaths(family string, weight int) []string {
	// Only installed-font registry metadata, filtered by the configured
	// family; never enumerate filesystem directories. Resolve exact file names.
	proc := syscall.NewLazyDLL("advapi32.dll").NewProc("RegEnumValueW")
	key, _ := syscall.UTF16PtrFromString(`SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`)
	family = strings.ToLower(strings.TrimSpace(family))
	if family == "" {
		return nil
	}
	var out []string
	for _, hive := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		var h syscall.Handle
		if syscall.RegOpenKeyEx(hive, key, 0, syscall.KEY_QUERY_VALUE, &h) != nil {
			continue
		}
		for i := uint32(0); i < 8192 && len(out) < 16; i++ {
			var name [512]uint16
			var data [2048]uint16
			nl, dlen, typ := uint32(len(name)), uint32(len(data)*2), uint32(0)
			ret, _, _ := proc.Call(uintptr(h), uintptr(i), uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&nl)), 0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(&dlen)))
			if ret == 259 {
				break
			}
			if ret != 0 || typ != syscall.REG_SZ && typ != syscall.REG_EXPAND_SZ {
				continue
			}
			label := strings.ToLower(syscall.UTF16ToString(name[:]))
			if label != family && !strings.HasPrefix(label, family+" ") && !strings.HasPrefix(label, family+"(") {
				continue
			}
			p := syscall.UTF16ToString(data[:])
			if p == "" {
				continue
			}
			if !filepath.IsAbs(p) {
				// System font registry uses relative file names under Windows/Fonts;
				// user fonts usually contain an absolute path.
				if filepath.Base(p) != p {
					continue
				}
				w := os.Getenv("WINDIR")
				if !filepath.IsAbs(w) {
					w = `C:\Windows`
				}
				p = filepath.Join(w, "Fonts", p)
			}
			out = append(out, p)
		}
		syscall.RegCloseKey(h)
	}
	return out
}
