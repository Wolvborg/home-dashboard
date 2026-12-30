package stats

import (
	"github.com/shirou/gopsutil/v4/mem"
)

type Swap struct {
	Used  uint64 `json:"used"`
	Total uint64 `json:"total"`
}

type Memory struct {
	Total   uint64  `json:"total"`
	Used    uint64  `json:"used"`
	Percent float64 `json:"percent"`
	Cached  uint64  `json:"cached"`
	Swap    *Swap   `json:"swap"`
}

func GetMemory() (Memory, error) {
	v, err := mem.VirtualMemory()

	if err != nil {
		return Memory{}, err
	}

	total := v.Total
	used := v.Used
	cached := v.Cached // from mem.VirtualMemory(), in bytes
	percent := v.UsedPercent

	memo := Memory{
		Total:   total,
		Used:    used,
		Percent: percent,
		Cached:  cached,
	}

	s, err := mem.SwapMemory()

	if err != nil {
		return memo, err
	}

	memo.Swap = &Swap{
		Used:  s.Used,
		Total: s.Total,
	}

	return memo, nil
}
