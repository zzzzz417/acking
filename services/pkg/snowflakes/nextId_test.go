package snowflakes

import (
	"fmt"
	"sync"
	"testing"

	"gorm.io/gorm/utils"
)

func BenchmarkGenerator_NextID_Parallel(b *testing.B) {
	idGen, _ := New(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = idGen.NextID()
		}
	})
}

func TestGenerator_NextID(t *testing.T) {
	idGen, _ := New(1)
	var total int = 5000
	var wg sync.WaitGroup
	var sm sync.Map
	var mux sync.Mutex
	var errCnt int = 0

	for range total {
		wg.Go(func() {
			preSelect, err := idGen.NextID()
			if err != nil {
				mux.Lock()
				errCnt++
				mux.Unlock()
				return
			}
			sm.Store(preSelect, struct{}{})
		})
	}
	wg.Wait()
	fmt.Println("err:" + utils.ToString(errCnt))
	fmt.Println("loaded: ", total-errCnt-syncMapSize(&sm))

	if (total - errCnt - syncMapSize(&sm)) > 0 {
		t.Fail()
	}
}

func syncMapSize(m *sync.Map) int {
	cnt := 0
	m.Range(func(k, v any) bool {
		cnt++
		fmt.Println(k)
		return true
	})
	return cnt
}
