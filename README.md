# 并发任务管理服务

一个展示 Go 并发特性的 REST API 服务，实现了任务的并发执行、状态管理和进度监控。

## 📋 项目特性

- ✅ **并发任务执行**：使用 goroutine 实现真正的并发
- ✅ **并发控制**：Worker Pool 模式限制最大并发数
- ✅ **任务状态管理**：pending、running、completed、failed、cancelled
- ✅ **进度跟踪**：实时更新任务执行进度
- ✅ **优雅关闭**：支持 Ctrl+C 优雅关闭，等待运行中的任务完成
- ✅ **Swagger UI**：自动生成 API 文档，启动即打开浏览器
- ✅ **批量操作**：支持批量创建任务

## 🏗️ 项目结构（精简版）

```
hello-go/
├── cmd/
│   └── server/
│       └── main.go              # 程序入口（优雅关闭、信号处理）
├── internal/                    # 私有应用代码
│   ├── handler/
│   │   └── task_handler.go      # HTTP 处理器（Controller）
│   ├── service/
│   │   └── task_service.go      # 核心并发逻辑
│   └── model/
│       └── task.go              # 任务模型（状态枚举、DTO）
├── configs/
│   └── config.yaml              # 配置文件
├── docs/                        # Swagger 自动生成的文档
├── scripts/
│   ├── test-api.bat             # Windows 测试脚本
│   └── test-api.sh              # Linux/macOS 测试脚本
├── SWAGGER_GUIDE.md             # Swagger 使用指南
├── TASK_API.md                  # API 详细文档
├── go.mod
└── go.sum
```

## 🚀 快速开始

### 启动服务

```bash
# 运行服务（会自动打开浏览器访问 Swagger UI）
go run cmd/server/main.go
```

启动后会自动打开：**http://localhost:8080/swagger/index.html**

### 测试 API

```bash
# 1. 创建 10 个测试任务
curl -X POST http://localhost:8080/api/tasks/quick/10

# 2. 查看所有任务
curl http://localhost:8080/api/tasks

# 3. 查看统计信息
curl http://localhost:8080/api/tasks/stats/summary

# 4. 创建单个任务
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"name":"测试任务","type":"quick","priority":5}'

# 5. 取消任务
curl -X DELETE http://localhost:8080/api/tasks/1
```

## 📡 API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/tasks` | 创建单个任务 |
| POST | `/api/tasks/batch` | 批量创建任务 |
| POST | `/api/tasks/quick/:count` | 快速创建测试任务 |
| GET | `/api/tasks` | 获取所有任务 |
| GET | `/api/tasks/:id` | 获取任务详情 |
| GET | `/api/tasks/stats/summary` | 获取统计信息 |
| DELETE | `/api/tasks/:id` | 取消任务 |
| GET | `/swagger/index.html` | Swagger UI 文档 |

## 🎯 核心并发特性

| Go 特性 | 应用场景 | .NET 对应 |
|--------|----------|----------|
| **goroutine** | 每个任务独立执行 | `Task.Run()` |
| **channel** | Worker Pool 限流 | `SemaphoreSlim` |
| **context.Context** | 任务取消控制 | `CancellationToken` |
| **sync.WaitGroup** | 等待任务完成 | `Task.WaitAll()` |
| **sync.RWMutex** | 保护共享数据 | `ReaderWriterLockSlim` |
| **atomic.Int64** | ID 生成器 | `Interlocked.Increment` |

## 📖 文档

- **[SWAGGER_GUIDE.md](SWAGGER_GUIDE.md)** - Swagger 使用指南
- **[TASK_API.md](TASK_API.md)** - 完整 API 文档

## 🔧 配置说明

`configs/config.yaml`:

```yaml
server:
  port: 8080
  mode: debug  # debug, release, test

task_service:
  max_workers: 5      # 最大并发任务数（类似 .NET 线程池大小）
  shutdown_timeout: 5s # 优雅关闭超时时间

task_types:
  quick: 2s   # 快速任务：2秒
  normal: 5s  # 普通任务：5秒
  heavy: 10s  # 重量级任务：10秒
```

## 🎓 学习要点

### 1. Worker Pool 模式

```go
// 限制最大并发数为 5
workers := make(chan struct{}, 5)

// 获取令牌（阻塞）
workers <- struct{}{}

// 释放令牌
defer func() { <-workers }()
```

### 2. 任务执行流程

```
创建任务 → pending
   ↓
获取 worker 令牌 → running
   ↓
分步执行（更新进度）
   ↓
完成/失败/取消 → completed/failed/cancelled
```

### 3. 优雅关闭

```go
// 1. 捕获 Ctrl+C 信号
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

// 2. 取消所有待执行任务
s.cancel()

// 3. 等待运行中的任务完成（最多 5 秒）
s.wg.Wait()
```

## 🆚 Go vs .NET 核心差异

| 特性 | Go | .NET |
|-----|-------|------|
| 并发原语 | goroutine + channel | Task + TPL Dataflow |
| 内存占用 | ~2KB/goroutine | ~1MB/thread |
| 取消操作 | context.Context | CancellationToken |
| 同步原语 | sync.Mutex, sync.WaitGroup | lock, Task.WaitAll |
| 访问控制 | 首字母大写=public | public/private 关键字 |

## 🛠️ 开发建议

### 修改代码后更新 Swagger

```bash
# 重新生成 Swagger 文档
swag init -g cmd/server/main.go -o docs

# 启动服务
go run cmd/server/main.go
```

### 调试并发控制

```bash
# 创建 20 个任务（超过 worker pool 大小 5）
curl -X POST http://localhost:8080/api/tasks/quick/20

# 立即查看统计，会发现最多只有 5 个任务是 "running" 状态
curl http://localhost:8080/api/tasks/stats/summary
```

## 📚 推荐学习路径

1. ✅ **理解本项目代码**
   - 阅读 [task_service.go](internal/service/task_service.go)
   - 理解 Worker Pool 模式

2. ✅ **修改参数实验**
   - 调整 `maxWorkers` 观察并发限制效果
   - 修改任务类型时长观察进度更新

3. ✅ **扩展功能**
   - 添加任务依赖关系
   - 实现任务重试机制
   - 添加任务优先级队列

4. ✅ **真实场景应用**
   - 数据库批量导入
   - 文件并发处理
   - API 聚合查询

## 🔗 参考资源

- [Go 官方文档](https://go.dev/doc/)
- [Gin 框架文档](https://gin-gonic.com/docs/)
- [Go by Example](https://gobyexample.com/)
- [Swag 文档](https://github.com/swaggo/swag)
- [Standard Go Project Layout](https://github.com/golang/go/wiki/StandardProjectLayout)

---

**Happy Coding! 🎉**

现在就试试吧：`go run cmd/server/main.go`
