package stats

import (
	"cmp"
	"home-dashboard/utils"
	"slices"
	"time"

	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

type Process struct {
	PID           int32   `json:"pid"`
	Name          string  `json:"name"`
	User          string  `json:"user"`
	CPUPercent    float64 `json:"cpuPercent"`
	Memory        uint64  `json:"memory"` // bytes
	MemoryPercent float64 `json:"memoryPercent"`
}

func GetProcesses() ([]Process, error) {
	procs, err := process.Processes()
	if err != nil {
		return nil, err
	}
	vm, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	// First reading: each process records its CPU time so far.
	for _, p := range procs {
		p.Percent(0)
	}
	time.Sleep(time.Second)

	list := []Process{}
	for _, p := range procs {
		cpu, err := p.Percent(0) // second reading: usage since the first
		if err != nil {
			continue // process ended during the wait
		}
		m, err := p.MemoryInfo()
		if err != nil {
			continue
		}
		name, _ := p.Name()
		user, _ := p.Username()

		list = append(list, Process{
			PID:           p.Pid,
			Name:          name,
			User:          user,
			CPUPercent:    utils.Round2(cpu),
			Memory:        m.RSS,
			MemoryPercent: utils.Round2(float64(m.RSS) / float64(vm.Total) * 100),
		})
	}

	slices.SortFunc(list, func(a, b Process) int {
		return cmp.Compare(b.CPUPercent, a.CPUPercent) // busiest first
	})
	return list, nil
}
