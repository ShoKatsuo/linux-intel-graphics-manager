package hardware

import (
	"encoding/binary"
	"testing"
)

func TestRegions(t *testing.T) {
	b := make([]byte, 184)
	binary.LittleEndian.PutUint32(b, 2)
	p := b[96:]
	binary.LittleEndian.PutUint16(p, 1)
	binary.LittleEndian.PutUint64(p[8:], 12<<30)
	binary.LittleEndian.PutUint64(p[16:], 2<<30)
	m, e := ParseRegions(b)
	if e != nil || m.Total != 12<<30 {
		t.Fatal(m, e)
	}
	f, ok := m.Free()
	if !ok || f != 10<<30 {
		t.Fatal(f)
	}
	if _, e = ParseRegions(b[:100]); e == nil {
		t.Fatal("truncated")
	}
}
