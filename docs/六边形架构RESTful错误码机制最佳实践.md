# 六边形架构 RESTful 错误码机制最佳实践

将错误码机制与六边形架构（Hexagonal Architecture，又称端口与适配器架构）结合，核心原则是：保持核心业务（Domain）的纯洁性，将传输层（HTTP/REST）的关注点隔离在外部。

在六边形架构中，领域层（Domain）不应该知道任何关于 HTTP 状态码（如 404、400）的存在。HTTP 状态码是驱动型适配器（Driving Adapter / Primary Adapter）的职责。

本文档提供一套遵循**开放封闭原则**、支持**微服务架构**、包含**完整三字段错误信息**的 Go 语言最佳实践方案。

---

## 1. 架构分层与错误流转模型

在六边形架构中，错误从内向外流转，并在此过程中不断被赋予新的含义：

```bash
+-----------------------------------------------------------------------+
| 外部：驱动型适配器 (Driving Adapter - 如 HTTP/Gin)                    |
| 职责：统一错误处理，记录日志，i18n转换，输出RESTful响应。             |
+---------------------------------------------------+-------------------+
                                                    |
                                                    v (调用)
+---------------------------------------------------+-------------------+
| 边界：输入端口 (Inbound Port - 如 UserService 接口)                   |
+---------------------------------------------------+-------------------+
                                                    |
                                                    v (实现)
+---------------------------------------------------+-------------------+
| 核心：领域层 (Domain / Use Case)                                      |
| 职责：定义自带HTTP映射信息的「领域错误」（Domain Error）。             |
+-----------------------------------------------------------------------+
                                                    |
                                                    v (调用)
+---------------------------------------------------+-------------------+
| 边界：输出端口 (Outbound Port - 如 UserRepository 接口)               |
+-----------------------------------------------------------------------+
                                                    |
                                                    v (实现)
+---------------------------------------------------+-------------------+
| 外部：驱动感应适配器 (Driven Adapter - 如 MySQL)                     |
| 职责：捕获底层技术错误，包装为领域错误，保留错误链。                  |
+-----------------------------------------------------------------------+
```

---

## 2. 核心设计原则

### 2.1 开放封闭原则（Open-Closed Principle）

**错误应该"自带"其 HTTP 映射信息**，而不是在某个集中式映射函数中通过 switch/case 来映射。这样：

- ✅ 新增错误类型时，无需修改已有代码
- ✅ 每个微服务可以独立定义和管理自己的错误码
- ✅ 错误定义即文档，一目了然

### 2.2 统一封装原则

使用 `domain.NewError()` 等构造函数统一创建错误，确保：

- ✅ 错误创建流程标准化
- ✅ 防止字段遗漏或拼写错误
- ✅ 便于未来扩展（如添加追踪ID、标签等）

### 2.3 三字段错误结构

每个错误应包含三个层次的信息：

| 字段 | 用途 | 示例 | 消费者 |
|------|------|------|--------|
| `code` | 机器识别码，客户端程序逻辑判断 | `User.NotFound` | 客户端程序 |
| `detail` | 内部调试信息，包含上下文参数 | `user id 'abc123' not found in database table 'users'` | 后端开发者 |
| `description` | 用户可见描述，支持国际化 | `"用户不存在"` / `"User not found"` | 最终用户 |

---

## 3. 代码具体落地

### 步骤一：在领域层定义自包含的领域错误

领域层的错误不再是简单的 `errors.New()`，而是一个结构体，自带 HTTP 映射信息：

```go
// internal/domain/error.go
package domain

import (
	"fmt"
	"net/http"
)

// ErrorCode 机器可读的错误码类型
type ErrorCode string

// 预定义错误码常量
const (
	// 通用错误
	ErrCodeInternal      ErrorCode = "Public.Internal"
	ErrCodeBadRequest    ErrorCode = "Public.BadRequest"
	ErrCodeUnauthorized  ErrorCode = "Public.Unauthorized"
	ErrCodeForbidden     ErrorCode = "Public.Forbidden"
	ErrCodeNotFound      ErrorCode = "Public.NotFound"
	ErrCodeConflict      ErrorCode = "Public.Conflict"
)

// DomainError 领域错误，自带HTTP映射信息，遵循开放封闭原则
type DomainError struct {
	Code        ErrorCode   // 机器识别码
	HttpStatus  int         // HTTP 状态码
	Description string      // 用户可见描述（由调用方通过 i18n 转换）
	Detail       string      // 内部调试信息，包含业务上下文
	Cause        error       // 底层错误，用于错误链追踪
	requestID    string      // 请求追踪ID（可选）
}

// Error 实现 error 接口
func (e *DomainError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Detail, e.Cause)
	}
	return e.Detail
}

// Unwrap 支持 errors.Unwrap()，实现错误链
func (e *DomainError) Unwrap() error {
	return e.Cause
}

// Wrap 包装底层错误，返回自身以支持链式调用
func (e *DomainError) Wrap(cause error) *DomainError {
	e.Cause = cause
	return e
}

// WithRequestID 设置请求追踪ID
func (e *DomainError) WithRequestID(requestID string) *DomainError {
	e.requestID = requestID
	return e
}

// GetHTTPStatus 获取HTTP状态码
func (e *DomainError) GetHTTPStatus() int {
	return e.HttpStatus
}

// GetCode 获取错误码
func (e *DomainError) GetCode() ErrorCode {
	return e.Code
}

// GetDescription 获取用户可见描述
func (e *DomainError) GetDescription() string {
	return e.Description
}

// GetDetail 获取调试详情
func (e *DomainError) GetDetail() string {
	return e.Detail
}

// NewError 创建新的领域错误（默认 500 状态码）
//
// 参数：
//   - code: 机器识别的错误码
//   - description: 用户可见描述
//   - detail: 内部调试信息（可选，如不传则使用 description）
//
// 示例：
//   domain.NewError("User.NotFound", "User not found", "user id 'abc123' not found")
func NewError(code ErrorCode, description string, detail string) *DomainError {
	if detail == "" {
		detail = description
	}
	return &DomainError{
		Code:        code,
		HttpStatus:  http.StatusInternalServerError, // 默认 500
		Description: description,
		Detail:      detail,
	}
}

// NewErrorWithStatus 创建新的领域错误（指定 HTTP 状态码）
//
// 参数：
//   - code: 机器识别的错误码
//   - httpStatus: HTTP 状态码
//   - description: 用户可见描述
//   - detail: 内部调试信息（可选，如不传则使用 description）
//
// 示例：
//   domain.NewErrorWithStatus("User.NotFound", http.StatusNotFound, "User not found", "user id 'abc123' not found")
func NewErrorWithStatus(code ErrorCode, httpStatus int, description string, detail string) *DomainError {
	if detail == "" {
		detail = description
	}
	return &DomainError{
		Code:        code,
		HttpStatus:  httpStatus,
		Description: description,
		Detail:      detail,
	}
}

// ============================================================
// 预定义错误常量（常用错误，直接使用即可）
// ============================================================

var (
	// ========== 通用错误 ==========

	// ErrInternal 内部错误 (500)
	ErrInternal = NewError(
		ErrCodeInternal,
		"Internal server error",
		"An unexpected error occurred",
	)

	// ErrBadRequest 请求参数错误 (400)
	ErrBadRequest = NewErrorWithStatus(
		ErrCodeBadRequest,
		http.StatusBadRequest,
		"Bad request",
		"Invalid request parameters",
	)

	// ErrUnauthorized 未认证 (401)
	ErrUnauthorized = NewErrorWithStatus(
		ErrCodeUnauthorized,
		http.StatusUnauthorized,
		"Unauthorized",
		"Authentication required",
	)

	// ErrForbidden 无权限 (403)
	ErrForbidden = NewErrorWithStatus(
		ErrCodeForbidden,
		http.StatusForbidden,
		"Forbidden",
		"Insufficient permissions",
	)

	// ErrNotFound 资源不存在 (404)
	ErrNotFound = NewErrorWithStatus(
		ErrCodeNotFound,
		http.StatusNotFound,
		"Not found",
		"Resource not found",
	)

	// ErrConflict 资源冲突 (409)
	ErrConflict = NewErrorWithStatus(
		ErrCodeConflict,
		http.StatusConflict,
		"Conflict",
		"Resource already exists",
	)
)
```

### 步骤二：业务层定义具体错误

每个业务模块定义自己的错误常量，遵循开放封闭原则：

```go
// internal/domain/user_error.go
package domain

var (
	// ErrUserNotFound 用户不存在 (404)
	ErrUserNotFound = &DomainError{
		Code:        "User.NotFound",
		HttpStatus:  http.StatusNotFound,
		Description: "User not found",
		Detail:      "The requested user does not exist",
	}

	// ErrUserAlreadyExists 用户已存在 (409)
	ErrUserAlreadyExists = &DomainError{
		Code:        "User.AlreadyExists",
		HttpStatus:  http.StatusConflict,
		Description: "User already exists",
		Detail:      "A user with this identifier already exists",
	}

	// ErrInvalidPassword 密码错误 (400)
	ErrInvalidPassword = &DomainError{
		Code:        "User.InvalidPassword",
		HttpStatus:  http.StatusBadRequest,
		Description: "Invalid password",
		Detail:      "The provided password is incorrect",
	}
)

// internal/domain/wallpaper_error.go
package domain

var (
	// ErrWallpaperNotFound 壁纸不存在 (404)
	ErrWallpaperNotFound = &DomainError{
		Code:        "Wallpaper.NotFound",
		HttpStatus:  http.StatusNotFound,
		Description: "Wallpaper not found",
		Detail:      "The requested wallpaper does not exist",
	}

	// ErrInvalidFileType 文件类型不支持 (400)
	ErrInvalidFileType = &DomainError{
		Code:        "Wallpaper.InvalidFileType",
		HttpStatus:  http.StatusBadRequest,
		Description: "Invalid file type",
		Detail:      "The uploaded file type is not supported",
	}
)
```

### 步骤三：在输出适配器中捕获并包装底层错误

基础设施层（如数据库、外部 API）会产生技术特有的错误。输出适配器需要捕获这些错误，并包装为领域错误上抛：

```go
// internal/adapters/outbound/repository/mysql_user_repository.go
package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"your-project/internal/domain"
)

type MySQLUserRepository struct {
	db *sql.DB
}

func NewMySQLUserRepository(db *sql.DB) *MySQLUserRepository {
	return &MySQLUserRepository{db: db}
}

func (r *MySQLUserRepository) FindByID(id string) (*domain.User, error) {
	var user domain.User
	err := r.db.QueryRow("SELECT id, username, email FROM users WHERE id = ?", id).
		Scan(&user.ID, &user.Username, &user.Email)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// 关键：包装领域错误，同时保留底层错误用于日志追踪
			// Detail 中包含具体业务上下文（user id）
			return nil, domain.ErrUserNotFound.Wrap(
				fmt.Errorf("database: no rows for user id %s", id),
			)
		}
		// 其他未知数据库错误，包装为内部错误
		return nil, domain.ErrInternal.Wrap(
			fmt.Errorf("database error while fetching user %s: %w", id, err),
		)
	}

	return &user, nil
}

func (r *MySQLUserRepository) Create(user *domain.User) error {
	_, err := r.db.Exec(
		"INSERT INTO users (id, username, email) VALUES (?, ?, ?)",
		user.ID, user.Username, user.Email,
	)

	if err != nil {
		// 检查唯一键冲突
		if isDuplicateKeyError(err) {
			return domain.ErrUserAlreadyExists.Wrap(
				fmt.Errorf("username %s already exists", user.Username),
			)
		}
		return domain.ErrInternal.Wrap(
			fmt.Errorf("database error while creating user: %w", err),
		)
	}

	return nil
}

// isDuplicateKeyError 检查是否是唯一键冲突错误
func isDuplicateKeyError(err error) bool {
	// MySQL/MariaDB 的唯一键冲突错误码
	return err != nil && (err.Error() == "Error 1062" ||
		strings.Contains(err.Error(), "Duplicate entry"))
}
```

### 步骤四：在 HTTP 适配器中实现统一错误处理

HTTP 适配器负责：记录完整错误日志、执行 i18n 转换、输出 RESTful 响应：

```go
// internal/adapters/inbound/http/error_handler.go
package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"your-project/internal/domain"
	"your-project/pkg/i18n"
)

// ErrorResponse RESTful 标准错误响应结构
type ErrorResponse struct {
	Code        string `json:"code"`                  // 机器识别码
	Description string `json:"description"`           // 用户可见描述（i18n）
	Detail      string `json:"detail,omitempty"`      // 内部调试信息（仅开发环境）
	RequestID   string `json:"request_id,omitempty"`  // 请求追踪ID
	Timestamp   string `json:"timestamp,omitempty"`   // 错误发生时间
}

// errorRespose 统一错误处理函数
//
// 功能：
// 1. 从 error 中提取 DomainError
// 2. 记录完整错误链日志（包含 Detail）
// 3. 进行 i18n 转换获取用户可见的 Description
// 4. 根据环境决定是否暴露 Detail
func errorRespose(c *gin.Context, err error) {
	// 1. 记录完整错误日志（包含错误链和 Detail）
	logger.Errorf("API Error [request_id=%s]: %+v", c.GetString("request_id"), err)

	// 2. 尝试提取 DomainError
	var domainErr *domain.DomainError
	if !errors.As(err, &domainErr) {
		// 如果不是 DomainError，使用默认内部错误
		domainErr = domain.ErrInternal.Wrap(err)
	}

	// 3. 从 ctx 获取语言，进行 i18n 转换
	lang := i18n.GetLanguageFromContext(c)
	description := i18n.T(lang, domainErr.GetDescription())

	// 4. 构建错误响应
	resp := ErrorResponse{
		Code:        string(domainErr.GetCode()),
		Description: description,
		RequestID:   c.GetString("request_id"),
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}

	// 仅在开发环境暴露 Detail（生产环境隐藏内部实现细节）
	if config.IsDevelopment() {
		resp.Detail = domainErr.GetDetail()
	}

	// 5. 返回对应的 HTTP 状态码和响应体
	c.JSON(domainErr.GetHTTPStatus(), resp)
}
```

### 步骤五：定义 i18n 工具

```go
// pkg/i18n/i18n.go
package i18n

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// 翻译映射（生产环境可替换为专业的 i18n 库）
var messages = map[string]map[string]string{
	"zh-CN": {
		// 通用错误
		"Internal server error":   "服务器内部错误，请稍后再试",
		"Bad request":             "请求参数有误",
		"Unauthorized":            "请先登录",
		"Forbidden":               "无权限访问",
		"Not found":               "资源不存在",
		"Conflict":                "资源冲突",

		// 用户相关错误
		"User not found":          "用户不存在",
		"User already exists":     "用户已存在",
		"Invalid password":        "密码不正确",

		// 壁纸相关错误
		"Wallpaper not found":     "壁纸不存在",
		"Invalid file type":       "不支持的文件类型",
	},
	"en-US": {
		// 通用错误
		"Internal server error":   "Internal server error, please try again later",
		"Bad request":             "Invalid request parameters",
		"Unauthorized":            "Authentication required",
		"Forbidden":               "Insufficient permissions",
		"Not found":               "Resource not found",
		"Conflict":                "Resource conflict",

		// 用户相关错误
		"User not found":          "User not found",
		"User already exists":     "User already exists",
		"Invalid password":        "Incorrect password",

		// 壁纸相关错误
		"Wallpaper not found":     "Wallpaper not found",
		"Invalid file type":       "Unsupported file type",
	},
}

// GetLanguageFromContext 从 Gin Context 获取语言设置
func GetLanguageFromContext(c *gin.Context) string {
	// 优先从 Context 中获取（可能由中间件设置）
	if lang := c.GetString("lang"); lang != "" {
		return lang
	}

	// 其次从 Accept-Language header 获取
	acceptLanguage := c.GetHeader("Accept-Language")
	if acceptLanguage != "" {
		if strings.Contains(acceptLanguage, "zh") {
			return "zh-CN"
		}
	}
	return "en-US" // 默认英文
}

// T 根据 lang 翻译 text
func T(lang, text string) string {
	if msgs, ok := messages[lang]; ok {
		if msg, ok := msgs[text]; ok {
			return msg
		}
	}
	// 兜底返回原文
	return text
}
```

### 步骤六：在 Handler 中使用

最后，HTTP Handler 变得非常简洁：

```go
// internal/adapters/inbound/http/user_handler.go
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"your-project/internal/application"
	"your-project/internal/domain"
)

type UserHandler struct {
	userService application.UserService
}

func NewUserHandler(userService application.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetUser(c *gin.Context) {
	userID := c.Param("id")

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		// 一行代码处理所有错误类型
		errorRespose(c, err)
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorRespose(c, domain.ErrBadRequest.Wrap(err))
		return
	}

	user, err := h.userService.CreateUser(req.Username, req.Password, req.Email)
	if err != nil {
		errorRespose(c, err)
		return
	}

	c.JSON(http.StatusCreated, user)
}
```

---

## 4. 完整的错误响应示例

### 4.1 开发环境响应

开发环境会暴露 `detail` 字段帮助调试：

```json
{
  "code": "User.NotFound",
  "description": "用户不存在",
  "detail": "user id 'abc123' not found in database table 'users'",
  "request_id": "req_01a2b3c4d5e6f",
  "timestamp": "2025-01-15T08:30:45Z"
}
```

### 4.2 生产环境响应

生产环境隐藏内部实现细节：

```json
{
  "code": "User.NotFound",
  "description": "用户不存在",
  "request_id": "req_01a2b3c4d5e6f",
  "timestamp": "2025-01-15T08:30:45Z"
}
```

### 4.3 内部错误响应

```json
{
  "code": "Public.Internal",
  "description": "服务器内部错误，请稍后再试",
  "request_id": "req_x1y2z3",
  "timestamp": "2025-01-15T08:35:12Z"
}
```

---

## 5. 在应用层（Application）中使用

应用服务层编排多个领域操作，可以使用预定义错误：

```go
// internal/application/user_service.go
package application

import (
	"your-project/internal/domain"
)

type UserService struct {
	userRepo    domain.UserRepository
	emailService domain.EmailService
}

func (s *UserService) RegisterUser(username, password, email string) (*domain.User, error) {
	// 检查用户名是否已存在
	existing, err := s.userRepo.FindByUsername(username)
	if err == nil && existing != nil {
		return nil, domain.ErrUserAlreadyExists
	}

	// 创建用户
	user, err := domain.NewUser(username, password, email)
	if err != nil {
		// 密码不满足强度要求等场景
		return nil, domain.ErrBadRequest.Wrap(err)
	}

	// 保存到数据库
	if err := s.userRepo.Save(user); err != nil {
		return nil, domain.ErrInternal.Wrap(err)
	}

	// 发送欢迎邮件
	if err := s.emailService.SendWelcomeEmail(email); err != nil {
		// 邮件发送失败不阻断注册流程，仅记录日志
		logger.Warnf("Failed to send welcome email: %v", err)
	}

	return user, nil
}
```

---

## 6. 为什么这是最佳实践？

### 6.1 遵循开放封闭原则

| 设计对比 | 原集中式映射 | 当前设计 |
|---------|------------|---------|
| 新增错误时 | 需修改 switch/case | 只需添加新的错误常量 |
| 微服务支持 | 所有服务共享映射逻辑 | 每个服务独立定义错误 |
| 代码位置 | 映射逻辑与错误定义分离 | 错误自带映射信息 |

### 6.2 完整的三字段支持

| 字段 | 用途 | 示例 | 环境控制 |
|------|------|------|---------|
| `code` | 机器识别，客户端编程 | `USER_NOT_FOUND` | 所有环境 |
| `detail` | 内部调试，含上下文 | `user id 'abc123' not found` | 仅开发环境 |
| `description` | 用户可见，i18n | `"用户不存在"` | 所有环境 |

### 6.3 统一封装与扩展性

```go
// 默认 500 状态码的简化版本
domain.NewError(code, description, detail)

// 指定状态码的完整版本
domain.NewErrorWithStatus(code, httpStatus, description, detail)

// 支持链式调用
domain.ErrUserNotFound.Wrap(underlyingError).WithRequestID(requestID)
```

### 6.4 完整的错误链追踪

```go
// Repository 层
return nil, domain.ErrUserNotFound.Wrap(
    fmt.Errorf("database: no rows for user id %s", id),
)

// 日志输出包含完整链路
// API Error: user not found: database: no rows for user id abc123
```

### 6.5 国际化支持

```go
// 从 Context 获取语言
lang := i18n.GetLanguageFromContext(c)
description := i18n.T(lang, domainErr.GetDescription())

// 客户端通过 Accept-Language 或 Context 控制语言
Accept-Language: zh-CN  → "用户不存在"
Accept-Language: en-US  → "User not found"
```

### 6.6 领域层纯洁性

```go
// domain 包完全不依赖 net/http
// HTTP 状态码只是错误的一个属性
// 可以轻松迁移到 gRPC、GraphQL 等其他协议
```

---

## 7. 错误码命名规范

采用 **2 段式** 命名格式：`模块名.错误标志`

```
{模块名}.{错误标志}
```

### 7.1 公共基础错误码

| 错误码 | HTTP 状态码 | 说明 |
|--------|------------|------|
| `Public.Internal` | 500 | 服务器内部错误 |
| `Public.BadRequest` | 400 | 请求参数错误 |
| `Public.Unauthorized` | 401 | 未认证 |
| `Public.Forbidden` | 403 | 无权限 |
| `Public.NotFound` | 404 | 资源不存在 |
| `Public.Conflict` | 409 | 资源冲突 |

### 7.2 业务模块错误码

| 模块 | 错误码示例 | 说明 |
|------|-----------|------|
| 用户 | `User.NotFound` | 用户不存在 |
| 用户 | `User.AlreadyExists` | 用户已存在 |
| 用户 | `User.InvalidPassword` | 密码错误 |
| 认证 | `Auth.TokenExpired` | Token 过期 |
| 认证 | `Auth.InvalidToken` | Token 无效 |
| 壁纸 | `Wallpaper.NotFound` | 壁纸不存在 |
| 壁纸 | `Wallpaper.InvalidFileType` | 文件类型不支持 |
| 分类 | `Category.NotFound` | 分类不存在 |
| 分类 | `Category.InvalidParent` | 无效的父分类 |

### 7.3 命名规则

- **模块名**：首字母大写，采用 PascalCase（如 `User`、`Wallpaper`、`Auth`）
- **错误标志**：首字母大写，采用 PascalCase（如 `NotFound`、`AlreadyExists`）
- **公共错误**：统一使用 `Public` 作为模块前缀

---

## 8. 与现有项目集成

### 8.1 集成到六边形架构

```
internal/
├── domain/
│   ├── error.go              # 领域错误定义
│   ├── user_error.go         # 用户模块错误
│   ├── wallpaper_error.go    # 壁纸模块错误
│   ├── user.go               # 领域模型
│   └── ...
├── application/
│   └── user_service.go        # 应用服务
├── interfaces/
│   ├── outbound_user_repository.go
│   └── ...
└── adapters/
    ├── inbound/
    │   └── http/
    │       ├── error_handler.go    # 统一错误处理
    │       └── user_handler.go     # HTTP 处理器
    └── outbound/
        └── repository/
            └── mysql_user_repository.go  # 数据库适配器
```

### 8.2 迁移步骤

1. **创建 `domain/error.go`**：定义 `DomainError` 结构体和预定义错误
2. **创建 `domain/*_error.go`**：各业务模块定义自己的错误常量
3. **创建 `http/error_handler.go`**：实现 `errorRespose` 统一处理函数
4. **创建 `pkg/i18n/`**：实现多语言消息
5. **更新 Repository 层**：包装底层错误为领域错误
6. **更新 Handler 层**：使用 `errorRespose` 统一处理

---

## 9. 总结

| 特性 | 说明 |
|------|------|
| **开放封闭** | 错误自带映射，新增无需修改核心代码 |
| **统一封装** | `NewError()` / `NewErrorWithStatus()` 标准化错误创建 |
| **三字段** | Code（机器）/Detail（开发）/Description（用户+i18n） |
| **错误链** | 完整保留底层错误，日志可追溯 |
| **微服务友好** | 每个服务独立定义和管理错误码 |
| **领域纯洁** | Domain 层无 HTTP 依赖，可迁移到其他协议 |
| **环境感知** | 开发环境暴露 Detail，生产环境隐藏 |
| **i18n 解耦** | 业务层从 Context 获取语言，自行调用 i18n 转换 |

这套设计在保持六边形架构核心优势的同时，解决了可扩展性、多语言、微服务等实际工程问题。
