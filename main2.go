package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Goroutine
func main2() {
	// version1()
	// version2()

	//任务数组
	tasks := []Task{
		func() {
			time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
			fmt.Println("   任务1: 处理完成")
		},
		func() {
			time.Sleep(time.Duration(200+rand.Intn(300)) * time.Millisecond)
			fmt.Println("   任务2: 处理完成")
		},
		func() {
			time.Sleep(time.Duration(150+rand.Intn(250)) * time.Millisecond)
			fmt.Println("   任务3: 处理完成")
		},
		func() {
			time.Sleep(time.Duration(50+rand.Intn(150)) * time.Millisecond)
			fmt.Println("   任务4: 处理完成")
		},
	}
	schedule(tasks)
}

func version1() {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			if i%2 == 1 {
				fmt.Println("奇数：", i)
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()

	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			if i%2 == 0 {
				fmt.Println("偶数：", i)
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()
	wg.Wait()
	fmt.Println("所有协程执行完成")
}

// 优化版本
func version2() {
	var wg sync.WaitGroup
	wg.Add(2)

	oddChan := make(chan bool)
	evenChan := make(chan bool)
	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i += 2 {
			if i%2 == 1 {
				<-oddChan
				fmt.Println("奇数：", i)
				evenChan <- true
			}
		}
	}()

	go func() {
		defer wg.Done()
		for i := 2; i <= 10; i += 2 {
			if i%2 == 0 {
				<-evenChan
				fmt.Println("偶数：", i)
				if i < 10 {
					oddChan <- true
				}
			}
		}
	}()

	oddChan <- true
	wg.Wait()
	close(oddChan)
	close(evenChan)
	fmt.Println("所有协程执行完成")
}

type Task func()

func schedule(task []Task) {
	var wg sync.WaitGroup
	wg.Add(len(task))

	startTime := time.Now()
	fmt.Printf("开始执行%d个任务...\n", len(task))

	for i, task := range task {
		go func(id int, t Task) {
			defer wg.Done()
			taskTime := time.Now()
			t()
			duration := time.Since(taskTime)
			fmt.Printf("执行任务%d完成，耗时:%v \n", id, duration)

		}(i, task)
	}

	wg.Wait()
	totalTime := time.Since(startTime)
	fmt.Printf("所有任务都执行完成，总耗时: %d", totalTime)
}
