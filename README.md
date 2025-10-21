# Go Web 应用 - 用户认证系统

基于 Gin 框架的 Go Web 应用，实现了完整的用户认证系统和 AI 聊天功能。

## 功能特性

- **用户注册** - 支持邮箱和用户名注册，密码加密存储
- **用户登录** - JWT Token 认证
- **密码加密** - 使用 bcrypt 加密用户密码
- **API 认证** - 基于 JWT 的 API 访问控制
- **AI 聊天** - 集成 OpenAI API 的聊天功能
- **SQLite 数据库** - 轻量级数据库，零配置

## 技术栈

- **语言**: Go 1.24.5
- **Web 框架**: Gin
- **ORM**: GORM
- **数据库**: SQLite
- **认证**: JWT (golang-jwt/jwt)
- **密码加密**: bcrypt

## 快速开始

### 前置要求

- Go 1.24 或更高版本
- 可选：OpenAI API Key（用于聊天功能）

### 安装依赖

```bash
cd service
go mod download
```

### 配置环境变量

```bash
# 如果需要使用聊天功能
export OPENAI_API_KEY=your_openai_api_key
```

### 编译和运行

```bash
cd service
go build -o go-web-server .
./go-web-server
```

服务器将在 `http://localhost:8080` 启动

## API 文档

详细的 API 文档请查看 [API.md](./API.md)

### 主要 API 端点

- `POST /api/register` - 用户注册
- `POST /api/login` - 用户登录
- `GET /api/me` - 获取当前用户信息（需要认证）
- `POST /api/chat` - AI 聊天（需要认证）
- `GET /api/health` - 健康检查

## 项目结构

```
.
├── service/                   # Go 后端服务
│   ├── main.go               # 程序入口
│   ├── controller/           # 控制器层
│   │   ├── auth.go          # 认证控制器
│   │   └── chat.go          # 聊天控制器
│   ├── middleware/          # 中间件
│   │   └── auth.go          # JWT 认证中间件
│   ├── model/               # 数据模型
│   │   └── user.go          # 用户模型
│   ├── database/            # 数据库配置
│   │   └── database.go      # 数据库初始化
│   └── utils/               # 工具函数
│       └── jwt.go           # JWT 工具
├── chat-ui/                  # Vue 3 前端
├── learn/                    # Go 学习示例代码
├── API.md                    # API 文档
└── README.md                 # 项目说明
```

## 使用示例

### 1. 注册用户

```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "name": "Test User"
  }'
```

### 2. 登录

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

### 3. 使用 Token 访问受保护的 API

```bash
# 保存登录时返回的 token
TOKEN="your_jwt_token_here"

# 获取当前用户信息
curl -X GET http://localhost:8080/api/me \
  -H "Authorization: Bearer $TOKEN"
```

## 安全特性

- **密码加密**: 所有密码使用 bcrypt 加密存储
- **JWT 认证**: 基于 Token 的无状态认证
- **输入验证**: 使用 Gin 的数据绑定和验证
- **CORS 支持**: 支持跨域请求

## 开发说明

### 添加新的 API 端点

1. 在 `controller/` 目录创建控制器函数
2. 在 `main.go` 中注册路由
3. 如需认证，将路由添加到 `protected` 路由组

### 修改 JWT 密钥

⚠️ **重要**: 在生产环境使用前，请修改 `utils/jwt.go` 中的 `jwtSecret`

```go
var jwtSecret = []byte("your-secure-random-key-here")
```

### 运行在生产模式

```bash
export GIN_MODE=release
./go-web-server
```

## 待办事项

- [ ] 添加用户密码重置功能
- [ ] 添加邮箱验证
- [ ] 实现刷新 Token 机制
- [ ] 添加 API 速率限制
- [ ] 集成前端 Vue UI
- [ ] 添加单元测试

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License
