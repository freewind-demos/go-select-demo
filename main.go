package main

import (
	"fmt"
	"time"
)

// 演示 Go 语言的 select 语句

func main() {
	// ========== 基本 select ==========
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "消息来自通道1"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "消息来自通道2"
	}()

	// select 等待多个通道
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("收到:", msg1)
		case msg2 := <-ch2:
			fmt.Println("收到:", msg2)
		}
	}

	// ========== 超时机制 ==========
	ch3 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch3 <- "最终消息"
	}()

	select {
	case msg := <-ch3:
		fmt.Println("收到:", msg)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("超时！没有收到消息")
	}

	// ========== 默认分支 ==========
	ch4 := make(chan int, 1)
	ch5 := make(chan int, 1)

	ch4 <- 10
	ch5 <- 20

	// 尝试非阻塞读取
	select {
	case <-ch4:
		fmt.Println("从 ch4 读取")
	case <-ch5:
		fmt.Println("从 ch5 读取")
	default:
		fmt.Println("没有通道准备好，使用默认分支")
	}

	// ========== 退出信号 ==========
	stop := make(chan bool)

	go func() {
		for {
			select {
			case <-stop:
				fmt.Println("收到停止信号，退出")
				return
			default:
				fmt.Println("工作中...")
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()

	time.Sleep(350 * time.Millisecond)
	stop <- true
	time.Sleep(50 * time.Millisecond)

	// ========== 随机选择 ==========
	c1, c2 := make(chan int), make(chan int)
	go func() { c1 <- 1 }()
	go func() { c2 <- 2 }()

	// 当多个通道同时就绪时，select 会随机选择一个
	for i := 0; i < 3; i++ {
		select {
		case <-c1:
			fmt.Println("选择了 c1")
		case <-c2:
			fmt.Println("选择了 c2")
		}
	}

	// ========== 死锁检测 ==========
	// 使用 default 避免死锁
	// 注意：如果没有 default 且没有通道就绪，会导致死锁
	nonBlocking := make(chan int)
	select {
	case <-nonBlocking:
		fmt.Println("收到消息")
	default:
		fmt.Println("通道未就绪，这是非阻塞的")
	}
}
