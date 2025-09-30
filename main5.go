package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func (sc *SafeCounter) add() {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	sc.count++
}

func (sc *SafeCounter) getCount() int {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	return sc.count
}

func main() {
	// method1()
	method2()
}

func method1() {
	var sc = SafeCounter{}
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 1000; j++ {
				sc.add()
			}
		}()
	}

	time.Sleep(time.Second)
	fmt.Println("程序执行完成,count: ", sc.getCount())
}

func method2() {
	var count int64
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				atomic.AddInt64(&count, 1)
			}
		}()
	}

	wg.Wait()
	fmt.Println("method2 程序执行完成,count: ", count)
}
