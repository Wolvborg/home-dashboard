package stats

import (
	"log"

	"github.com/shirou/gopsutil/v4/disk"
)

type Disk struct {
	Path        string  `json:"path"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	PercentUsed float64 `json:"percent"`
	Device      string  `json:"device"`
}

func allDisk(parts []disk.PartitionStat) ([]Disk, error) {

	var disks []Disk
	seen := map[string]bool{}
	for _, p := range parts {

		if seen[p.Device] {
			continue
		}

		d, err := disk.Usage(p.Mountpoint)
		if err != nil {
			log.Println("skipping disk", p.Mountpoint, err)
			continue
		}

		seen[p.Device] = true
		disks = append(disks, Disk{
			Path:        p.Mountpoint,
			Total:       d.Total,
			Used:        d.Used,
			PercentUsed: d.UsedPercent,
			Device:      p.Device,
		})
	}

	return disks, nil
}

func GetDisk() ([]Disk, error) {

	parts, err := disk.Partitions(false)

	if err != nil {
		return []Disk{}, err
	}

	disk, err := allDisk(parts)

	if err != nil {
		return []Disk{}, err
	}

	return disk, nil
}
