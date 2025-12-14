package strategy

import (
	// "log"

	"github.com/saketV8/orbit-go/internal/config"
)

func SelectStrategy(c *config.Config) any {
	// log.Printf("Current strategy: %v", c.Strategy)
	log.Printf("Current strategy: %v", c.Server.Strategy)

	// switch c.Strategy {
	switch c.Server.Strategy {
	case "roundrobin", "round-robin", "rr":
		return NewRoundRobbin()
	case "weighted-roundrobin", "weighted-round-robin", "wrr":
		return NewWeightedRoundRobbin()
	case "random":
		return NewRandom()
	case "least", "least-connection", "leastconnection":
		return NewLeastConnection()
	case "iphash", "ip-hash":
		return NewIpHash()
	default:
		// default strategy
		return NewRoundRobbin()
	}
}

// strat := &strategy.RoundRobbin{}
// strat := strategy.NewRoundRobbin()
//
// strat := &strategy.LeastConnection{}
// strat := strategy.NewLeastConnection()
//
// strat := strategy.NewIpHash()
// strat := &strategy.IpHash{}
//
// strat := strategy.NewRandom()
// strat := &strategy.Random{Rnd: rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), uint64(time.Now().UnixNano())+1))}
