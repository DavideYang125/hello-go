# 并发任务管理服务 API 文档

## 📋 项目简介

这是一个展示 Go 并发特性的 REST API 服务，实现了任务的并发执行、状态管理和进度监控。

### 核心并发特性

| Go 特性 | .NET 对应 | 说明 |
|--------|----------|------|
| **goroutine** | Task/ThreadPool | 轻量级线程，每个任务在独立 goroutine 中执行 |
| **channel** | Channel | 用于 goroutine 间通信的管道 |
| **context.Context** | CancellationToken | 控制任务生命周期和取消 |
| **sync.WaitGroup** | Task.WaitAll | 等待多个 goroutine 完成 |
| **sync.Mutex** | lock/lock | 保护共享数据的并发访问 |
| **sync.RWMutex** | ReaderWriterLockSlim | 读写锁，支持多读单写 |
| **atomic** | Interlocked | 原子操作，无锁并发 |

## 🏗️ 项目结构

```
hello-go/
├── cmd/server/main.go              # 程序入口
├── internal/
│   ├── model/task.go               # 任务模型
│   ├── service/task_service.go     # 核心并发逻辑
│   └── handler/task_handler.go     # HTTP 处理器
├── configs/config.yaml             # 配置文件
└── scripts/test-api.bat            # API 测试脚本
```

## 🚀 快速开始

### 启动服务

```bash
# 方式 1：直接运行
go run cmd/server/main.go

# 方式 2：编译后运行
go build -o bin/server.exe cmd/server/main.go
./bin/server.exe

# 方式 3：使用脚本
scripts\build.bat
bin\server.exe
```

### 测试 API

```bash
# Windows
scripts\test-api.bat

# Linux/macOS
./scripts/test-api.sh
```

## 📡 API 接口

### 基础信息

**Base URL**: `http://localhost:8080`

**通用响应格式**:
```json
{
  "code": 200,
  "message": "Success",
  "data": { ... }
}
```

---

### 1. 健康检查

**请求**:
```
GET /health
```

**响应**:
```json
{
  "status": "healthy",
  "time": "2025-02-25T10:30:00Z"
}
```

---

### 2. 创建任务

**请求**:
```
POST /api/tasks
Content-Type: application/json

{
  "name": "任务名称",
  "type": "quick",          // quick(2s) | normal(5s) | heavy(10s)
  "priority": 5             // 1-10，数字越大优先级越高
}
```

**响应**:
```json
{
  "code": 201,
  "message": "Task created successfully",
  "data": {
    "id": 1,
    "name": "任务名称",
    "type": "quick",
    "status": "pending",
    "priority": 5,
    "progress": 0,
    "created_at": "2025-02-25T10:30:00Z"
  }
}
```

---

### 3. 批量创建任务

**请求**:
```
POST /api/tasks/batch
Content-Type: application/json

[
  {
    "name": "任务1",
    "type": "quick",
    "priority": 3
  },
  {
    "name": "任务2",
    "type": "heavy",
    "priority": 8
  }
]
```

**响应**:
```json
{
  "code": 201,
  "message": "Batch tasks created",
  "data": {
    "created": 2,
    "failed": 0,
    "errors": []
  }
}
```

---

### 4. 快速创建测试任务

**请求**:
```
POST /api/tasks/quick/:count
```

**示例**:
```bash
curl -X POST http://localhost:8080/api/tasks/quick/10
```

创建 10 个随机类型的测试任务。

---

### 5. 获取所有任务

**请求**:
```
GET /api/tasks
```

**响应**:
```json
{
  "code": 200,
  "message": "Success",
  "data": {
    "total": 10,
    "tasks": [
      {
        "id": 1,
        "name": "Auto Task 1",
        "type": "quick",
        "status": "running",
        "progress": 50.0,
        "priority": 1,
        "created_at": "2025-02-25T10:30:00Z"
      }
    ]
  }
}
```

**任务状态枚举**:
- `pending` - 待执行
- `running` - 执行中
- `completed` - 已完成
- `failed` - 失败
- `cancelled` - 已取消

---

### 6. 获取任务详情

**请求**:
```
GET /api/tasks/:id
```

**示例**:
```bash
curl http://localhost:8080/api/tasks/1
```

**响应**:
```json
{
  "code": 200,
  "message": "Success",
  "data": {
    "id": 1,
    "name": "Auto Task 1",
    "type": "quick",
    "status": "completed",
    "priority": 1,
    "progress": 100.0,
    "result": {
      "message": "Task completed successfully",
      "processed_at": "2025-02-25T10:30:05Z",
      "random_value": 123
    },
    "created_at": "2025-02-25T10:30:00Z",
    "started_at": "2025-02-25T10:30:00Z",
    "completed_at": "2025-02-25T10:30:02Z",
    "duration": 2000
  }
}
```

---

### 7. 取消任务

**请求**:
```
DELETE /api/tasks/:id
```

**示例**:
```bash
curl -X DELETE http://localhost:8080/api/tasks/2
```

**响应**:
```json
{
  "code": 200,
  "message": "Task cancelled successfully"
}
```

**注意**: 只能取消状态为 `running` 或 `pending` 的任务。

---

### 8. 获取统计信息

**请求**:
```
GET /api/tasks/stats/summary
```

**响应**:
```json
{
  "code": 200,
  "message": "Success",
  "data": {
    "total": 10,
    "pending": 2,
    "running": 3,
    "completed": 4,
    "failed": 0,
    "cancelled": 1
  }
}
```

---

## 🎯 并发控制说明

### Worker Pool 模式

服务使用 Worker Pool 模式限制并发任务数量：

```go
// 最大并发数：5
maxWorkers := 5

// 每个 goroutine 执行前获取令牌
s.workers <- struct{}{}  // 获取令牌（如果池满则阻塞）

// 任务执行完后释放令牌
defer func() { <-s.workers }()
```

**效果**：
- 即使创建 100 个任务，同时最多只有 5 个在运行
- 类似 .NET 的 `ThreadPool.SetMinThreads` 和 `SemaphoreSlim`

### 优雅关闭

```go
// 1. 取消所有待执行任务
s.cancel()

// 2. 等待运行中的任务完成（最多 5 秒）
s.wg.Wait()

// 3. 超时强制退出
context.WithTimeout(ctx, 5*time.Second)
```

---

## 📊 任务执行流程

```
创建任务 → pending
   ↓
获取 worker 令牌 → running
   ↓
分步执行（更新进度）
   ↓
完成/失败/取消 → completed/failed/cancelled
```

**进度更新频率**：
- `quick` 任务：2 秒，分 5 步（每 0.4 秒更新一次）
- `normal` 任务：5 秒，分 10 步（每 0.5 秒更新一次）
- `heavy` 任务：10 秒，分 20 步（每 0.5 秒更新一次）

---

## 🔍 实战场景演示

### 场景 1：创建并监控任务

```bash
# 1. 创建任务
TASK_ID=$(curl -s -X POST http://localhost:8080/api/tasks/quick/1 | jq -r '.data.tasks[0].id')

# 2. 轮询任务状态
while true; do
  curl -s http://localhost:8080/api/tasks/$TASK_ID | jq '.data.status, .data.progress'
  sleep 1
done
```

### 场景 2：测试并发限制

```bash
# 创建 20 个任务（超过 worker pool 大小 5）
curl -X POST http://localhost:8080/api/tasks/quick/20

# 查看统计，最多只有 5 个任务同时处于 running 状态
curl http://localhost:8080/api/tasks/stats/summary
```

### 场景 3：优雅关闭测试

```bash
# 1. 启动服务
go run cmd/server/main.go

# 2. 创建多个任务
curl -X POST http://localhost:8080/api/tasks/quick/10

# 3. 立即按 Ctrl+C，观察日志：
#    - 运行中的任务会完成
#    - 未执行的任务会被取消
#    - 等待 5 秒后强制退出
```

---

## 🐛 调试技巧

### 查看日志

服务启动后会输出详细日志：

```
🚀 Task Management Server starting on :8080
[GIN] 2025/02/25 - 10:30:00 | 201 |     235ms |  127.0.0.1 | POST /api/tasks/quick/10
Task 1 completed in 2000ms
Task 2 completed in 2005ms
...
```

### 性能监控

```bash
# 使用 Apache Bench 测试并发性能
ab -n 1000 -c 10 http://localhost:8080/api/tasks/stats/summary

# 预期结果：
# - Requests per second: 5000+ req/s
# - 99% 请求在 10ms 内完成
```

---

## 📚 学习要点

### 1. goroutine 的轻量级特性

```go
// 创建 goroutine 的成本极低（约 2KB 内存）
// 可以轻松创建成千上万个 goroutine
go func() {
    // 异步执行任务
}()
```

### 2. channel 的妙用

```go
// 使用 buffered channel 实现 semaphore
workers := make(chan struct{}, 5)  // 容量 5

// 获取令牌（阻塞）
workers <- struct{}{}

// 释放令牌
<-workers
```

### 3. context 的传播

```go
// 创建可取消的 context
ctx, cancel := context.WithCancel(context.Background())

// 在 goroutine 中监听取消信号
select {
case <-ctx.Done():
    return  // context 被取消，退出
}
```

---

## 🆚 Go vs .NET 并发对比

| 特性 | Go | .NET |
|-----|-------|------|
| 并发原语 | goroutine + channel | Task + TPL Dataflow |
| 内存占用 | ~2KB/goroutine | ~1MB/thread |
| 调度方式 | M:N 调度器 | OS 线程 + ThreadPool |
| 取消操作 | context.Context | CancellationToken |
| 同步原语 | sync.Mutex, sync.WaitGroup | lock, Task.WaitAll |
| 通信方式 | channel（推荐） | 共享内存 + lock |

---

## 🎓 推荐学习路径

1. ✅ **理解本项目代码**
   - 阅读 [task_service.go](internal/service/task_service.go)
   - 理解 Worker Pool 模式

2. ✅ **修改参数实验**
   - 修改 `maxWorkers` 观察并发限制效果
   - 修改任务类型时长观察进度更新

3. ✅ **扩展功能**
   - 添加任务依赖关系
   - 实现任务重试机制
   - 添加任务优先级队列

4. ✅ **真实场景应用**
   - 数据库批量导入
   - 文件并发处理
   - API 聚合查询

---

## 🔗 相关资源

- [Go Concurrency Patterns](https://go.dev/doc/effective_go#concurrency)
- [Go by Example: Goroutines](https://gobyexample.com/goroutines)
- [Go by Example: Channels](https://gobyexample.com/channels)
- [Context Package](https://go.dev/pkg/context/)
- [Sync Package](https://go.dev/pkg/sync/)

---

**Happy Coding! 🎉**
