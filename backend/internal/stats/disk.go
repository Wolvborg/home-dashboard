package stats

type Disk struct{}

func GetDisk() (Disk, error) {
	return Disk{}, nil
}
