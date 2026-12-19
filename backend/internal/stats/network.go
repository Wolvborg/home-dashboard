package stats

type Network struct{}

func GetNetwork() (Network, error) {
	return Network{}, nil
}
