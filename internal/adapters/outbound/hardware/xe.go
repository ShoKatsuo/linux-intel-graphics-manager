package hardware

import (
	"encoding/binary"
	"errors"
	domain "graphicsmanager.local/community/internal/domain/hardware"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

// Linux DRM Xe UAPI: DRM_IOCTL_XE_DEVICE_QUERY, query MEM_REGIONS.
// https://docs.kernel.org/gpu/driver-uapi.html
// Only used for the amd64 Linux build; no writes or configuration changes.
type xeQuery struct {
	Extensions  uint64
	Query, Size uint32
	Data        uint64
	Reserved    [2]uint64
}

func ioctl(fd uintptr, q *xeQuery) error {
	const request = 0xc0286440
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL, fd, request, uintptr(unsafe.Pointer(q)))
	if err != 0 {
		return err
	}
	return nil
}
func ParseRegions(b []byte) (domain.Memory, error) {
	var m domain.Memory
	if len(b) < 8 {
		return m, errors.New("short region header")
	}
	n := int(binary.LittleEndian.Uint32(b))
	if n > (len(b)-8)/88 {
		return m, errors.New("short region data")
	}
	for i := 0; i < n; i++ {
		p := b[8+i*88 : 8+(i+1)*88]
		if binary.LittleEndian.Uint16(p) != 1 {
			continue
		}
		total := binary.LittleEndian.Uint64(p[8:])
		used := binary.LittleEndian.Uint64(p[16:])
		if used > total || ^uint64(0)-m.Total < total || ^uint64(0)-m.Used < used {
			return domain.Memory{}, errors.New("invalid memory region")
		}
		m.Total += total
		m.Used += used
	}
	if m.Total == 0 {
		return m, errors.New("no local memory")
	}
	return m, nil
}
func ReadXeMemory(node string) (domain.Memory, error) {
	f, e := os.OpenFile(node, os.O_RDWR, 0)
	if e != nil {
		return domain.Memory{}, e
	}
	defer f.Close()
	q := xeQuery{Query: 1}
	if e = ioctl(f.Fd(), &q); e != nil {
		return domain.Memory{}, e
	}
	if q.Size < 8 || q.Size > 1<<20 {
		return domain.Memory{}, errors.New("invalid query size")
	}
	b := make([]byte, q.Size)
	q.Data = uint64(uintptr(unsafe.Pointer(&b[0])))
	e = ioctl(f.Fd(), &q)
	runtime.KeepAlive(b)
	if e != nil {
		return domain.Memory{}, e
	}
	if int(q.Size) > len(b) {
		return domain.Memory{}, errors.New("changed query size")
	}
	return ParseRegions(b[:q.Size])
}

// The kernel returns zero used bytes without CAP_PERFMON or CAP_SYS_ADMIN.
// Never show this zero as an actual reading.
func CanReadXeUsage() bool {
	b, e := os.ReadFile("/proc/self/status")
	if e != nil {
		return false
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "CapEff:") {
			v, e := strconv.ParseUint(strings.TrimSpace(strings.TrimPrefix(l, "CapEff:")), 16, 64)
			return e == nil && (v&((1<<38)|(1<<21))) != 0
		}
	}
	return false
}
