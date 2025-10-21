# Go Web API 文档

## 简介

这是一个使用 Gin 框架构建的 Go Web 应用，提供用户认证和聊天功能。

### 技术栈

- **框架**: Gin Web Framework
- **数据库**: SQLite (使用 GORM)
- **认证**: JWT (JSON Web Tokens)
- **密码加密**: bcrypt

## API 端点

### 公开端点

#### 1. 健康检查

```
GET /api/health
```

**响应示例**:
```json
{
  "message": "Server is running"
}
```

#### 2. 用户注册

```
POST /api/register
```

**请求体**:
```json
{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123",
  "name": "Test User"
}
```

**验证规则**:
- `username`: 必填，3-50 个字符，唯一
- `email`: 必填，有效的邮箱格式，唯一
- `password`: 必填，最少 6 个字符
- `name`: 可选

**成功响应** (201 Created):
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "name": "Test User"
  }
}
```

**错误响应**:
- 400 Bad Request: 验证失败
- 409 Conflict: 用户名或邮箱已存在

#### 3. 用户登录

```
POST /api/login
```

**请求体**:
```json
{
  "username": "testuser",
  "password": "password123"
}
```

**成功响应** (200 OK):
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "name": "Test User"
  }
}
```

**错误响应**:
- 400 Bad Request: 请求格式错误
- 401 Unauthorized: 用户名或密码错误

### 需要认证的端点

以下端点需要在请求头中包含 JWT token：

```
Authorization: Bearer <your_jwt_token>
```

#### 4. 获取当前用户信息

```
GET /api/me
```

**成功响应** (200 OK):
```json
{
  "id": 1,
  "username": "testuser",
  "email": "test@example.com",
  "name": "Test User"
}
```

**错误响应**:
- 401 Unauthorized: Token 无效或过期

#### 5. 聊天 (OpenAI)

```
POST /api/chat
```

**注意**: 需要设置环境变量 `OPENAI_API_KEY`

**请求体**:
```json
{
  "model": "gpt-4o-mini",
  "messages": [
    {
      "role": "user",
      "content": "Hello, how are you?"
    }
  ]
}
```

**成功响应** (200 OK):
```json
{
  "message": "I'm doing well, thank you! How can I help you today?"
}
```

**错误响应**:
- 400 Bad Request: 请求格式错误
- 401 Unauthorized: Token 无效或过期
- 500 Internal Server Error: OpenAI API 调用失败

## 认证流程

1. **注册/登录**: 用户注册或登录后获得 JWT token
2. **保存 Token**: 客户端保存 token（建议存储在 localStorage 或 cookie）
3. **使用 Token**: 在所有受保护的 API 请求中，在 Authorization 头中包含 token
4. **Token 过期**: Token 有效期为 24 小时，过期后需要重新登录

## 使用示例

### 1. 注册新用户

```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "secure123",
    "name": "John Doe"
  }'
```

### 2. 登录

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "secure123"
  }'
```

### 3. 获取用户信息

```bash
curl -X GET http://localhost:8080/api/me \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 4. 发送聊天消息

```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "model": "gpt-4o-mini",
    "messages": [
      {"role": "user", "content": "Hello!"}
    ]
  }'
```

## 环境变量

```bash
# OpenAI API Key (聊天功能需要)
export OPENAI_API_KEY=your_openai_api_key_here

# Gin 运行模式 (可选，默认 debug)
export GIN_MODE=release
```

## 启动服务器

```bash
cd service
go build -o go-web-server .
./go-web-server
```

服务器将在 `http://localhost:8080` 上运行

## 数据库

应用使用 SQLite 数据库，数据库文件为 `go-web.db`，会在首次启动时自动创建。

## 安全注意事项

⚠️ **生产环境注意事项**:

1. **JWT Secret**: 修改 `utils/jwt.go` 中的 `jwtSecret`，使用强随机字符串
2. **CORS**: 根据需要修改 CORS 设置，不要在生产环境使用 `*`
3. **HTTPS**: 在生产环境使用 HTTPS
4. **环境变量**: 使用环境变量管理敏感信息
5. **速率限制**: 考虑添加 API 速率限制
6. **日志**: 不要在日志中输出敏感信息

## 项目结构

```
service/
├── main.go                 # 主入口，路由配置
├── controller/
│   ├── auth.go            # 认证控制器（注册、登录）
│   └── chat.go            # 聊天控制器
├── middleware/
│   └── auth.go            # JWT 认证中间件、CORS
├── model/
│   └── user.go            # 用户模型
├── database/
│   └── database.go        # 数据库初始化
└── utils/
    └── jwt.go             # JWT 工具函数
```
