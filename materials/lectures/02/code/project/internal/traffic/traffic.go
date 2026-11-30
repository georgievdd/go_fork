package traffic

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"example.com/lecture/project/internal/conversion"
)

var (
	held  []byte
	mu    sync.Mutex
	value byte
)

func seconds(w http.ResponseWriter, r *http.Request) (time.Duration, bool) {
	n, err := strconv.Atoi(r.URL.Query().Get("seconds"))
	if err != nil || n < 1 || n > 30 {
		http.Error(w, "seconds от 1 до 30", http.StatusBadRequest)
		return 0, false
	}
	return time.Duration(n) * time.Second, true
}

func Work(w http.ResponseWriter, r *http.Request) {
	d, ok := seconds(w, r)
	if !ok {
		return
	}
	end := time.Now().Add(d)
	var total float64
	for time.Now().Before(end) {
		for i := range 8192 {
			rubles, _ := conversion.ToRubles(float64(i+1), "USD")
			total += rubles
		}
		if r.Context().Err() != nil {
			return
		}
	}
	fmt.Fprintf(w, "%.2f RUB\n", total)
}

func Alloc(w http.ResponseWriter, r *http.Request) {
	mb, err := strconv.Atoi(r.URL.Query().Get("mb"))
	if err != nil || mb < 1 || mb > 64 {
		http.Error(w, "mb от 1 до 64", http.StatusBadRequest)
		return
	}
	data := make([]byte, mb<<20)
	for i := 0; i < len(data); i += 4096 {
		data[i] = 1
	}
	mu.Lock()
	held = data
	mu.Unlock()
	fmt.Fprintf(w, "держу %d MiB\n", mb)
}

func Sleep(w http.ResponseWriter, r *http.Request) {
	d, ok := seconds(w, r)
	if !ok {
		return
	}
	select {
	case <-time.After(d):
		fmt.Fprintln(w, "готово")
	case <-r.Context().Done():
		return
	}
}

func Contend(w http.ResponseWriter, r *http.Request) {
	d, ok := seconds(w, r)
	if !ok {
		return
	}
	end := time.Now().Add(d)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for time.Now().Before(end) && r.Context().Err() == nil {
				mu.Lock()
				value++
				time.Sleep(time.Millisecond)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Fprintln(w, "готово")
}
