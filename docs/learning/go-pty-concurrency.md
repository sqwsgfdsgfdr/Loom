# Go 并发实战笔记：PTY 终端引擎的四大核心模式

> 本文沉淀自 Loom `T2.1`（`backend/internal/pty`），总结了 Go 后台流式服务中最经典、面试与工程实战最高频的 4 个并发设计模式。

---

## 1. 为什么 `readLoop` 读完字节必须「拷贝一份新切片」？

```go
buf := make([]byte, 4096)
for {
    n, err := s.proc.Read(buf)
    if n > 0 {
        chunk := make([]byte, n)
        copy(chunk, buf[:n]) // ★ 关键！不能直接发 buf[:n]
        broadcast(chunk)
    }
}
```

* **原因**：Go 的切片本质上是指向底层数组的“窗口”。如果直接把 `buf[:n]` 发进 Channel，下一微秒 `readLoop` 进入下一轮 `Read(buf)` 就会把新字节覆盖写进同一块内存，此时 WebSocket 协程刚从 Channel 里拿出来准备发给前端的数据就会瞬间变成乱码串台！
* **口诀**：**跨协程传递切片，要么彻底移交所有权不再碰它，要么先拷贝一份不可变副本。**

---

## 2. 慢消费者保护：为什么广播必须用 `select + default`？

```go
select {
case ch <- chunk:
default:
    // 观众队列满了，直接跳过
}
```

* **原因**：终端进程（如 Claude Code）把输出写进 OS 管道，Go 的 `readLoop` 负责把管道里的水抽走。如果某个浏览器窗口卡死了、它的 Channel 塞满 64 条不再消费，阻塞式 `ch <- chunk` 会把 `readLoop` 卡住 → OS 管道很快写满 → **操作系统会挂起整个 AI 子进程**。
* **原则**：**在多路扇出广播（Fan-out）模型里，永远不要让最慢的消费者反向阻塞生产者。**

---

## 3. 原子快照 + 订阅：同一把锁消除「0 丢字 / 0 重复」竞态窗口

```go
s.mu.Lock()
snapshot = s.ring.Snapshot()       // 1. 拍历史录像
ch := make(chan []byte, 64)
s.subscribers[subID] = ch          // 2. 登记直播间
s.mu.Unlock()
```

* **如果不合在同一把锁里**：先拍快照 → 放锁 → 此时 `readLoop` 抢到锁写入了新字节 `X` → 再加锁登记 `ch` → 结果 `snapshot` 里没有 `X`，`ch` 里也没有 `X`，字节 `X` 永久消失！
* **核心思想**：**凡是需要“先读历史状态、再订阅后续增量事件”的场景（终端重连、消息队列、配置热监听），快照与注册必须在同一临界区内原子完成。**

---

## 4. 释放锁之后再触发外部回调（防重入死锁）

```go
s.mu.Lock()
s.closed = true
// 关闭并清空全部 subscribers
s.mu.Unlock() // ★ 先放锁！

if s.onExit != nil {
    s.onExit(s.id, exitCode) // ★ 再调外部回调
}
```

* **原因**：Go 的 `sync.Mutex` **不是可重入锁**（同一个协程连续两次 `Lock()` 会直接永久死锁）。你永远不知道调用方传进来的 `onExit` 会不会在里面调用 `session.Snapshot()` 或 `manager.Kill()`，所以**永远不要拿着内部锁去调外部回调函数**！
