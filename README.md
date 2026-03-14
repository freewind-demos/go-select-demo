# Go Select Demo

## 简介

演示 Go 语言中的 select 语句，用于多通道操作。

## 基本原理

select 监听多个通道，任意一个就绪时执行对应分支。类似 switch 但用于通道。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-select-demo
go run main.go
```

## 教程

### 基本 select

```go
select {
case msg1 := <-ch1:
    fmt.Println("收到:", msg1)
case msg2 := <-ch2:
    fmt.Println("收到:", msg2)
}
```

### 超时机制

```go
select {
case msg := <-ch:
    fmt.Println("收到:", msg)
case <-time.After(500 * time.Millisecond):
    fmt.Println("超时")
}
```

### 默认分支

```go
select {
case <-ch:
    fmt.Println("收到")
default:
    fmt.Println("没有通道就绪")
}
```

### 要点

1. 多个通道就绪时随机选择
2. 使用 default 避免阻塞
3. 配合超时使用
4. 可用于退出信号
