package hardware

// Memory describes driver-reported local memory; free is an estimate, not an allocation guarantee.
type Memory struct{ Total, Used uint64 }

func (m Memory) Free() (uint64, bool) {
	if m.Total == 0 || m.Used > m.Total {
		return 0, false
	}
	return m.Total - m.Used, true
}
