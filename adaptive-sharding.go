import (
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

const (
	shards     = 5
	records    = 10000
	workers    = 16
	iterations = 50000
	interval   = 2
)

type Shard struct {
	data  map[int]int
	load  int64
	mutex sync.RWMutex
}

var cluster []*Shard
var routing map[int]int
var committed int64

func newShard() *Shard {
	return &Shard{data: make(map[int]int)}
}

func monitor() []int64 {
	stats := make([]int64, shards)
	for i := 0; i < shards; i++ {
		stats[i] = atomic.LoadInt64(&cluster[i].load)
	}
	return stats
}

func minShard(stats []int64) int {
	min := 0
	for i := 1; i < len(stats); i++ {
		if stats[i] < stats[min] {
			min = i
		}
	}
	return min
}

func rebalance() {
	stats := monitor()
	target := minShard(stats)
	for k := 0; k < records; k++ {
		if rand.Intn(1000) < 2 {
			routing[k] = target
		}
	}
}

func router(key int) int {
	return routing[key]
}

func execute(key int) {
	node := router(key)
	s := cluster[node]

	s.mutex.Lock()
	s.data[key]++
	s.mutex.Unlock()

	atomic.AddInt64(&s.load, 1)
	atomic.AddInt64(&committed, 1)
}

func worker(wg *sync.WaitGroup) {
	for i := 0; i < iterations; i++ {
		key := rand.Intn(records)
		execute(key)
	}
	wg.Done()
}

func balancer(stop chan bool) {
	ticker := time.NewTicker(time.Second * interval)
	for {
		select {
		case <-ticker.C:
			rebalance()
		case <-stop:
			return
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	cluster = make([]*Shard, shards)
	routing = make(map[int]int)

	for i := 0; i < shards; i++ {
		cluster[i] = newShard()
	}

	for k := 0; k < records; k++ {
		routing[k] = k % shards
	}

	stop := make(chan bool)
	go balancer(stop)

	start := time.Now()

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker(&wg)
	}

	wg.Wait()
	stop <- true

	elapsed := time.Since(start).Seconds()
	tps := float64(committed) / elapsed

	fmt.Println("Transactions:", committed)
	fmt.Println("Time(sec):", elapsed)
	fmt.Println("Throughput(TPS):", int(tps))
}

