package strategy

import (
	"math/rand/v2"
	"sync/atomic"
	"time"

	"github.com/saketV8/orbit-go/internal/backend"
	"github.com/saketV8/orbit-go/internal/logger"
)

var log = logger.NewLog("")

// for strategy which does not requires IP Address
type Strategy interface {
	NextBackend([]*backend.Backend) *backend.Backend
}

// ====================================================================================
// Round Robbin
// ====================================================================================
type RoundRobbin struct {
	count atomic.Int64
}

// for &strategy.RoundRobbin{}
func NewRoundRobbin() *RoundRobbin {
	return &RoundRobbin{}
}

func (rr *RoundRobbin) NextBackend(backends []*backend.Backend) *backend.Backend {
	// edge case
	if len(backends) == 0 {
		return nil
	}

	// example:
	// 0 % 4 = 0
	// 1 % 4 = 1
	// 2 % 4 = 2
	// 3 % 4 = 3
	// 4 % 4 = 0
	// 5 % 4 = 1
	// and so on....
	//

	// idx := int(rr.count.Load()) % len(backends)
	// // increment the counter
	// rr.count.Add(1)
	//
	// this avoid race condtion between Add and Load
	idx := int(rr.count.Add(1)-1) % len(backends)
	return backends[idx]
	// Implemented :)
}

// ====================================================================================
// Weighted Round Robbin
// ====================================================================================
type WeightedRoundRobbin struct {
	count atomic.Int64
}

// for &strategy.RoundRobbin{}
func NewWeightedRoundRobbin() *WeightedRoundRobbin {
	return &WeightedRoundRobbin{}
}

func (wrr *WeightedRoundRobbin) NextBackend(backends []*backend.Backend) *backend.Backend {
	// edge case
	if len(backends) == 0 {
		return nil
	}

	// TODO:
	// smooth weighted round robbin

	// we first calc the totalweight
	var totalWeight int64
	for _, backend := range backends {
		weight := backend.Weight.Load()
		// default weight is zero in config, so here making it 1 when it is zero
		if weight <= 0 {
			weight = 1
		}

		totalWeight += int64(weight)
	}

	// this is virtual pos in a ranage from [0, totalWeight)
	slot := int64(wrr.count.Load() % totalWeight)
	// increment the counter
	wrr.count.Add(1)

	// this measures ==> up to which slot no. we have counted so far
	var accumulatedWeight int64
	for _, backend := range backends {
		weight := backend.Weight.Load()
		// default weight is zero in config, so here making it 1 when it is zero
		if weight <= 0 {
			weight = 1
		}

		accumulatedWeight += int64(weight)
		if slot < accumulatedWeight {
			return backend
		}
	}

	return nil
}

// ====================================================================================
// Random Selection
// ====================================================================================
type Random struct {
	// rnd *rand.Rand
	// making it public
	Rnd *rand.Rand
}

// for easy acess of the &strategy.Random{Rnd: rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), uint64(time.Now().UnixNano())+1))}
func NewRandom() *Random {
	return &Random{Rnd: rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), uint64(time.Now().UnixNano())+1))}
}

func (r *Random) NextBackend(backends []*backend.Backend) *backend.Backend {
	// edge case
	if len(backends) == 0 {
		return nil
	}
	n := len(backends)
	// return backends[r.Rnd.IntN(n)]
	// global rand is thread safe, so I am using this one
	return backends[rand.IntN(n)]
}

// ====================================================================================
// Least Connection
// ====================================================================================
type LeastConnection struct {
}

// for &strategy.LeastConnection{}
func NewLeastConnection() *LeastConnection {
	return &LeastConnection{}
}
func (lconn *LeastConnection) NextBackend(backends []*backend.Backend) *backend.Backend {
	// edge case
	if len(backends) == 0 {
		return nil
	}

	// choosing the best which have the least connection currently
	var least_connection_backend *backend.Backend

	// choosing from backends list which have least connection
	for _, b := range backends {
		// if the <least_connection_backend> is nil then set the <b> to <least_connection_backend>
		if least_connection_backend == nil {
			least_connection_backend = b
		} else if b.GetConnCount() < least_connection_backend.GetConnCount() {
			least_connection_backend = b
		}
	}
	return least_connection_backend
}
