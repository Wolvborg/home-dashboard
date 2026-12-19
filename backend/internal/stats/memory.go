package stats

import (
	"github.com/shirou/gopsutil/v4/mem"
)

type Memory struct {
	Total   uint64  `json:"total"`
	Used    uint64  `json:"used"`
	Percent float64 `json:"percent"`
}

func GetMemory() (Memory, error) {
	v, err := mem.VirtualMemory()

	if err != nil {
		return Memory{}, err
	}

	total := v.Total
	used := v.Used
	percent := v.UsedPercent

	return Memory{
		Total:   total,
		Used:    used,
		Percent: percent,
	}, nil
}
