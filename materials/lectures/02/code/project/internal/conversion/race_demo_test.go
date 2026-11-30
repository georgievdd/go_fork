//go:build demo_race

package conversion

import (
	"sync"
	"testing"
)

func TestRaceDemo(t *testing.T) {
	var total int
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10000; j++ {
				total++
			}
		}()
	}
	wg.Wait()
	if total == 0 {
		t.Fatal("пустой результат")
	}
}
