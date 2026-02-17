import (
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)
const (
	shards      = 5
	records     = 10000
	workers     = 16
	iterations  = 50000
)
type Shard struct {
	data map[int]int
	mu   sync.RWMutex
}
var db []*Shard
var committed int64
func newShard() *Shard {
	return &Shard{data: make(map[int]int)}
}
func presentation(k int) {
	business(k)
}
func business(k int) {
	persistence(k)
}
func persistence(k int) {
	node := k % shards
	storage(node, k)
}
func storage(node int, k int) {
	s := db[node]
	s.mu.Lock()
	s.data[k]++
	s.mu.Unlock()
	atomic.AddInt64(&committed, 1)
}
func worker(wg *sync.WaitGroup) {
	for i := 0; i < iterations; i++ {
		key := rand.Intn(records)
		presentation(key)
	}
	wg.Done()
}
func main() {
	rand.Seed(time.Now().UnixNano())
	db = make([]*Shard, shards)
	for i := 0; i < shards; i++ {
		db[i] = newShard()
	}
	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker(&wg)
	}
	wg.Wait()
	elapsed := time.Since(start).Seconds()
	tps := float64(committed) / elapsed
	fmt.Println("Transactions:", committed)
	fmt.Println("Time(sec):", elapsed)
	fmt.Println("Throughput(TPS):", int(tps))
}
