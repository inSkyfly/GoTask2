package main

import (
	"fmt"
	"sync"
	"time"
)

// Channel
func main4() {
	// title1()
	title2()
}

func title1() {
	var wg sync.WaitGroup
	wg.Add(2)

	var ch = make(chan int, 5)

	go sendData(&wg, ch)
	go receiveData(&wg, ch)

	wg.Wait()
	fmt.Println("所有程序执行完成")
}

func sendData(wg *sync.WaitGroup, ch chan<- int) {
	defer wg.Done()
	defer close(ch)
	for i := 1; i <= 10; i++ {
		fmt.Println("发送的数据: ", i)
		ch <- i
		time.Sleep(100 * time.Millisecond)
	}
}

func receiveData(wg *sync.WaitGroup, ch <-chan int) {
	defer wg.Done()
	for v := range ch {
		fmt.Println("接收到的数据: ", v)
		time.Sleep(100 * time.Millisecond)
	}
}

func title2() {
	var ch = make(chan int, 10)
	go func() {
		for i := 1; i <= 100; i++ {
			fmt.Println("发送的数据: ", i)
			ch <- i
			time.Sleep(100 * time.Millisecond)
		}
	}()

	go func() {
		for v := range ch {
			fmt.Println("接收到的数据: ", v)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	time.Sleep(15 * time.Second)
	fmt.Println("所有程序执行完成")
}
