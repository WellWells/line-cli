package line

import (
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

var (
	crypt32           = windows.NewLazySystemDLL("crypt32.dll")
	procCryptProtect  = crypt32.NewProc("CryptProtectData")
	procCryptUnprotct = crypt32.NewProc("CryptUnprotectData")
	kernel32Free      = windows.NewLazySystemDLL("kernel32.dll").NewProc("LocalFree")
)

func newBlob(b []byte) dataBlob {
	if len(b) == 0 {
		return dataBlob{}
	}
	return dataBlob{cbData: uint32(len(b)), pbData: &b[0]}
}

func (b dataBlob) bytes() []byte {
	if b.cbData == 0 || b.pbData == nil {
		return nil
	}
	return append([]byte(nil), unsafe.Slice(b.pbData, b.cbData)...)
}

func dpapiProtect(plain []byte) ([]byte, error) { return dpapiProtectFor(plain, nil) }
func dpapiUnprotect(enc []byte) ([]byte, error) { return dpapiUnprotectFor(enc, nil) }

// dpapiProtectFor encrypts plain for this Windows user; with a purpose,
// opening it takes the same one (DPAPI's optional entropy).
func dpapiProtectFor(plain, purpose []byte) ([]byte, error) {
	return dpapiCall(procCryptProtect, plain, purpose)
}

func dpapiUnprotectFor(enc, purpose []byte) ([]byte, error) {
	return dpapiCall(procCryptUnprotct, enc, purpose)
}

// cryptUIForbidden makes DPAPI fail rather than show a window.
const cryptUIForbidden = 0x1

func dpapiCall(proc *windows.LazyProc, b, purpose []byte) ([]byte, error) {
	in, entropy := newBlob(b), newBlob(purpose)
	var with unsafe.Pointer
	if len(purpose) > 0 {
		with = unsafe.Pointer(&entropy)
	}
	var out dataBlob
	r, _, err := proc.Call(
		uintptr(unsafe.Pointer(&in)), 0, uintptr(with), 0, 0, cryptUIForbidden,
		uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return nil, err
	}
	defer kernel32Free.Call(uintptr(unsafe.Pointer(out.pbData)))
	got := out.bytes()
	if out.pbData != nil {
		clear(unsafe.Slice(out.pbData, out.cbData))
	}
	return got, nil
}

func storedKeyPath() string { return filepath.Join(storeDir(), "key.dat") }

func loadStoredKey() ([]byte, bool) {
	enc, err := os.ReadFile(storedKeyPath())
	if err != nil || len(enc) == 0 {
		return nil, false
	}
	plain, err := dpapiUnprotect(enc)
	if err != nil || len(plain) == 0 {
		return nil, false
	}
	return plain, true
}

func saveKey(passphrase []byte) error {
	enc, err := dpapiProtect(passphrase)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(storeDir(), 0o700); err != nil {
		return err
	}
	return writeFileAtomic(storedKeyPath(), enc)
}

func forgetKey() error {
	err := os.Remove(storedKeyPath())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
