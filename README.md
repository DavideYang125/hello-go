# Go 项目结构说明

## 项目结构（Go Standard Project Layout）

```
hello-go/
├── cmd/                    # 应用程序入口点
│   └── server/            # 可执行程序（类似 .NET 的 Web API 项目）
│       └── main.go        # Main 函数（类似 .NET 的 Program.cs）
│
├── internal/              # 私有应用代码（不能被外部项目导入）
│   ├── handler/           # HTTP 处理器（类似 .NET Controller）
│   │   └── user_handler.go
│   ├── service/           # 业务逻辑层（类似 .NET Service）
│   │   └── user_service.go
│   ├── repository/        # 数据访问层（类似 .NET Repository）
│   │   └── user_repository.go
│   └── model/             # 数据模型（类似 .NET Model/Entity）
│       └── user.go
│
├── pkg/                   # 可被外部使用的库代码
│   └── api/              # 公共 API 或工具库
│
├── api/                   # API 协议定义文件
│   ├── http/             # HTTP API 定义
│   └── grpc/             # gRPC 定义（如果使用）
│
├── configs/               # 配置文件
│   └── config.yaml       # 应用配置（类似 .NET 的 appsettings.json）
│
├── test/                  # 额外的测试数据和工具
├── docs/                  # 设计和用户文档
├── scripts/               # 构建、安装、分析等脚本
│
├── go.mod                 # Go 模块定义（类似 .NET 的 .csproj）
└── go.sum                 # 依赖版本锁定（类似 .NET 的 packages.lock.json）
```

## 目录详解（.NET 对比）

| Go 目录 | .NET 对应 | 说明 |
|---------|-----------|------|
| `cmd/` | 项目入口 | 存放可执行程序的 main 函数 |
| `internal/` | 内部项目 | 私有代码，外部无法导入 |
| `pkg/` | 类库项目 | 可被其他项目引用的公共代码 |
| `api/` | OpenAPI/Swagger | API 协议和接口定义 |
| `configs/` | appsettings.json | 配置文件 |
| `test/` | 测试项目 | 测试数据和测试工具 |
| `docs/` | 文档 | 项目文档 |
| `scripts/` | 脚本 | 构建和部署脚本 |

## 分层架构（类似 .NET 分层）

```
Handler (Controller)
    ↓
Service (Business Logic)
    ↓
Repository (Data Access)
    ↓
Database
```

## 运行项目

```bash
# 运行项目
go run cmd/server/main.go

# 或使用 go build 编译
go build -o bin/server.exe cmd/server/main.go
./bin/server.exe
```

## 测试 API

```bash
# 获取所有用户
curl http://localhost:8080/api/users

# 获取指定用户
curl http://localhost:8080/api/users/1

# 创建新用户
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"张三","email":"zhangsan@example.com","age":25}'
```

## Go vs .NET 核心差异

### 1. 依赖注入
- **.NET**: 内置 DI 容器
- **Go**: 通常手动注入或使用 Wire、Fx 等工具

### 2. 错误处理
- **.NET**: try-catch 异常处理
- **Go**: 返回 error 值，显式检查

### 3. 项目结构
- **.NET**: Solution + 多个项目文件
- **Go**: 单个模块，目录结构组织

### 4. 访问控制
- **.NET**: public/private/internal 关键字
- **Go**: 首字母大写=public，小写=private

## 推荐学习路径

1. ✅ 基础语法（变量、函数、结构体）
2. ✅ 接口和方法
3. ✅ 包管理和模块系统
4. ✅ 并发编程（goroutine、channel）
5. ✅ Web 框架（Gin、Echo）
6. ✅ ORM（GORM、Ent）
7. ✅ 测试（testing 包）

## 参考资源

- [Go 官方文档](https://go.dev/doc/)
- [Gin 框架文档](https://gin-gonic.com/docs/)
- [Go by Example](https://gobyexample.com/)
- [Standard Go Project Layout](https://github.com/golang/go/wiki/StandardProjectLayout)
