# RBAC 权限系统实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 构建基于 Casbin RBAC with domains 的内部权限模块，包含用户/部门/角色/资源/菜单管理及 JWT 鉴权。

**Architecture:** Gin HTTP 层 → JWT 中间件(身份) → Casbin 中间件(鉴权) → Handler → GORM Service 层。Casbin 通过自建适配器从 casbin_rules 表加载策略，策略变更触发内存重载。

**Tech Stack:** Go 1.22+, Casbin v3, Gin, GORM + SQLite3, golang-jwt/v5

---

## 文件结构

```
rbac-design/
├── model.conf
├── main.go
├── go.mod
├── internal/
│   ├── db/
│   │   ├── sqlite.go
│   │   └── migrate.go
│   ├── model/
│   │   ├── user.go
│   │   ├── role.go
│   │   ├── resource.go
│   │   ├── menu.go
│   │   └── casbin_rule.go
│   ├── adapter/
│   │   └── adapter.go
│   ├── middleware/
│   │   ├── jwt.go
│   │   └── rbac.go
│   ├── handler/
│   │   ├── auth.go
│   │   ├── user.go
│   │   ├── role.go
│   │   ├── permission.go
│   │   ├── resource.go
│   │   └── menu.go
│   └── service/
│       ├── auth_service.go
│       ├── permission_service.go
│       └── menu_service.go
```

---

### Task 1: 初始化 Go 模块与依赖

**Files:**
- Create: `go.mod`

- [ ] **Step 1: 初始化模块**

```bash
cd /Users/youzhilane/0x37/myworkspace/github.com/yixy/rbac-design
go mod init rbac-design
```

- [ ] **Step 2: 安装核心依赖**

```bash
go get github.com/gin-gonic/gin@v1.9.1
go get github.com/casbin/casbin/v3@v3.14.0
go get github.com/golang-jwt/jwt/v5@v5.2.0
go get gorm.io/gorm@v1.25.7
go get gorm.io/driver/sqlite@v1.5.5
go get golang.org/x/crypto
```

- [ ] **Step 3: 验证依赖**

```bash
go mod tidy
go build ./...
```

- [ ] **Step 4: Commit**

```bash
git init
git add go.mod go.sum
git commit -m "feat: initialize go module with core dependencies"
```

---

### Task 2: 数据库初始化与迁移

**Files:**
- Create: `internal/db/sqlite.go`
- Create: `internal/db/migrate.go`

- [ ] **Step 1: 编写数据库初始化**

`internal/db/sqlite.go`:

```go
package db

import (
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(dsn string) error {
    var err error
    DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Info),
    })
    return err
}

func GetDB() *gorm.DB {
    return DB
}
```

- [ ] **Step 2: 编写自动迁移（包含全部 10 张表）**

`internal/db/migrate.go`:

```go
package db

import "rbac-design/internal/model"

func AutoMigrate() error {
    return DB.AutoMigrate(
        &model.User{},
        &model.Department{},
        &model.UserDepartment{},
        &model.Role{},
        &model.UserRole{},
        &model.Resource{},
        &model.Action{},
        &model.CasbinRule{},
        &model.Menu{},
        &model.MenuHierarchy{},
    )
}
```

- [ ] **Step 3: 验证表创建**

```bash
go build ./internal/db/...
```

- [ ] **Step 4: Commit**

```bash
git add internal/db/
git commit -m "feat: add database init and auto-migration for all 10 tables"
```

---

### Task 3: 数据模型定义 — 用户身份层

**Files:**
- Create: `internal/model/user.go`

- [ ] **Step 1: 编写 User、Department、UserDepartment 模型**

`internal/model/user.go`:

```go
package model

type User struct {
    UserID       string `gorm:"column:user_id;primaryKey"`
    Username     string `gorm:"column:username;not null;unique"`
    UserName     string `gorm:"column:user_name;not null;default:''"`
    Email        string `gorm:"column:email;not null;unique"`
    Phone        string `gorm:"column:phone;default:''"`
    PasswordHash string `gorm:"column:password_hash;not null"`
    PasswordSalt string `gorm:"column:password_salt;not null"`
    PasswordAlgo string `gorm:"column:password_algo;not null;default:bcrypt"`
    AlgoVersion  int    `gorm:"column:algo_version;not null;default:1"`
    Status       int    `gorm:"column:status;not null;default:1"`
    IsDeleted    int    `gorm:"column:is_deleted;not null;default:0"`
    CreatedAt    string `gorm:"column:created_at;default:(datetime('now'))"`
    UpdatedAt    string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (User) TableName() string { return "users" }

type Department struct {
    DepID       string `gorm:"column:dep_id;primaryKey"`
    DepName     string `gorm:"column:dep_name;not null"`
    DepEmail    string `gorm:"column:dep_email;default:''"`
    ParentDepID string `gorm:"column:parent_dep_id;default:''"`
    IsDeleted   int    `gorm:"column:is_deleted;not null;default:0"`
    CreatedAt   string `gorm:"column:created_at;default:(datetime('now'))"`
    UpdatedAt   string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Department) TableName() string { return "departments" }

type UserDepartment struct {
    ID        uint   `gorm:"primaryKey;autoIncrement"`
    UserID    string `gorm:"column:user_id;not null"`
    DepID     string `gorm:"column:dep_id;not null"`
    IsDeleted int    `gorm:"column:is_deleted;not null;default:0"`
    CreatedAt string `gorm:"column:created_at;default:(datetime('now'))"`
    UpdatedAt string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (UserDepartment) TableName() string { return "user_departments" }
```

- [ ] **Step 2: 验证编译**

```bash
go build ./internal/model/...
```

- [ ] **Step 3: Commit**

```bash
git add internal/model/user.go
git commit -m "feat: add user, department, user_department models"
```

---

### Task 4: 数据模型定义 — 权限策略层

**Files:**
- Create: `internal/model/role.go`
- Create: `internal/model/resource.go`
- Create: `internal/model/casbin_rule.go`

- [ ] **Step 1: 编写 Role、UserRole 模型**

`internal/model/role.go`:

```go
package model

type Role struct {
    RoleID       string `gorm:"column:role_id;primaryKey"`
    RoleName     string `gorm:"column:role_name;not null"`
    ParentRoleID string `gorm:"column:parent_role_id;default:''"`
    IsDeleted    int    `gorm:"column:is_deleted;not null;default:0"`
    CreatedAt    string `gorm:"column:created_at;default:(datetime('now'))"`
    UpdatedAt    string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Role) TableName() string { return "roles" }

type UserRole struct {
    ID        uint   `gorm:"primaryKey;autoIncrement"`
    UserID    string `gorm:"column:user_id;not null"`
    RoleID    string `gorm:"column:role_id;not null"`
    IsDeleted int    `gorm:"column:is_deleted;not null;default:0"`
    CreatedAt string `gorm:"column:created_at;default:(datetime('now'))"`
    UpdatedAt string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (UserRole) TableName() string { return "user_roles" }
```

- [ ] **Step 2: 编写 Resource、Action 模型**

`internal/model/resource.go`:

```go
package model

type Resource struct {
    ResCode     string `gorm:"column:res_code;primaryKey"`
    ResName     string `gorm:"column:res_name;not null"`
    ResType     string `gorm:"column:res_type;not null;default:api"`
    Description string `gorm:"column:description;default:''"`
    IsDeleted   int    `gorm:"column:is_deleted;not null;default:0"`
    CreatedAt   string `gorm:"column:created_at;default:(datetime('now'))"`
    UpdatedAt   string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Resource) TableName() string { return "resources" }

type Action struct {
    ActionCode string `gorm:"column:action_code;primaryKey"`
    ActionName string `gorm:"column:action_name;not null"`
    IsDeleted  int    `gorm:"column:is_deleted;not null;default:0"`
    CreatedAt  string `gorm:"column:created_at;default:(datetime('now'))"`
    UpdatedAt  string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Action) TableName() string { return "actions" }
```

- [ ] **Step 3: 编写 CasbinRule 模型**

`internal/model/casbin_rule.go`:

```go
package model

type CasbinRule struct {
    ID         uint   `gorm:"primaryKey;autoIncrement"`
    Ptype      string `gorm:"column:ptype;not null;default:p"`
    RoleID     string `gorm:"column:role_id;not null;default:''"`
    Domain     string `gorm:"column:domain;not null;default:''"`
    ResCode    string `gorm:"column:res_code;not null;default:''"`
    ActionCode string `gorm:"column:action_code;not null;default:''"`
    Extra1     string `gorm:"column:extra1;default:''"`
    Extra2     string `gorm:"column:extra2;default:''"`
}

func (CasbinRule) TableName() string { return "casbin_rules" }
```

- [ ] **Step 4: 验证编译**

```bash
go build ./internal/model/...
```

- [ ] **Step 5: Commit**

```bash
git add internal/model/
git commit -m "feat: add role, resource, action, casbin_rule models"
```

---

### Task 5: 数据模型定义 — 菜单展示层

**Files:**
- Create: `internal/model/menu.go`

- [ ] **Step 1: 编写 Menu、MenuHierarchy 模型**

`internal/model/menu.go`:

```go
package model

type Menu struct {
    MenuCode  string `gorm:"column:menu_code;primaryKey"`
    MenuName  string `gorm:"column:menu_name;not null"`
    Icon      string `gorm:"column:icon;default:''"`
    Route     string `gorm:"column:route;default:''"`
    ResCode   string `gorm:"column:res_code;default:''"`
    Contact   string `gorm:"column:contact;default:''"`
    Copyright string `gorm:"column:copyright;default:''"`
    IsVisible int    `gorm:"column:is_visible;not null;default:1"`
    IsDeleted int    `gorm:"column:is_deleted;not null;default:0"`
    CreatedAt string `gorm:"column:created_at;default:(datetime('now'))"`
    UpdatedAt string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Menu) TableName() string { return "menus" }

type MenuHierarchy struct {
    ID             uint   `gorm:"primaryKey;autoIncrement"`
    ParentMenuCode string `gorm:"column:parent_menu_code;not null;default:''"`
    MenuCode       string `gorm:"column:menu_code;not null"`
    SortOrder      int    `gorm:"column:sort_order;not null;default:0"`
    IsVisible      int    `gorm:"column:is_visible;not null;default:1"`
    IsDeleted      int    `gorm:"column:is_deleted;not null;default:0"`
    CreatedAt      string `gorm:"column:created_at;default:(datetime('now'))"`
    UpdatedAt      string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (MenuHierarchy) TableName() string { return "menu_hierarchy" }
```

- [ ] **Step 2: 验证编译**

```bash
go build ./internal/model/...
```

- [ ] **Step 3: Commit**

```bash
git add internal/model/menu.go
git commit -m "feat: add menu and menu_hierarchy models"
```

---

### Task 6: Casbin 模型文件

**Files:**
- Create: `model.conf`

- [ ] **Step 1: 编写 model.conf**

`model.conf`:

```ini
[request_definition]
r = sub, dom, obj, act

[policy_definition]
p = sub, dom, obj, act

[role_definition]
g = _, _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub, r.dom) && (r.dom == p.dom || p.dom == "*") && r.obj == p.obj && r.act == p.act
```

- [ ] **Step 2: Commit**

```bash
git add model.conf
git commit -m "feat: add casbin rbac with domains model"
```

---

### Task 7: Casbin 自定义适配器

**Files:**
- Create: `internal/adapter/adapter.go`

- [ ] **Step 1: 编写适配器**

`internal/adapter/adapter.go`:

```go
package adapter

import (
    "fmt"

    "github.com/casbin/casbin/v3/model"
    "github.com/casbin/casbin/v3/persist"
    "gorm.io/gorm"
    "rbac-design/internal/model"
)

type CasbinAdapter struct {
    db *gorm.DB
}

func New(db *gorm.DB) *CasbinAdapter {
    return &CasbinAdapter{db: db}
}

func (a *CasbinAdapter) LoadPolicy(m model.Model) error {
    var rules []model.CasbinRule
    if err := a.db.Find(&rules).Error; err != nil {
        return err
    }
    for _, r := range rules {
        line := fmt.Sprintf("%s, %s, %s, %s, %s", r.Ptype, r.RoleID, r.Domain, r.ResCode, r.ActionCode)
        persist.LoadPolicyLine(line, m)
    }
    a.loadRoleInheritance(m)
    return nil
}

func (a *CasbinAdapter) loadRoleInheritance(m model.Model) {
    var roles []model.Role
    a.db.Where("parent_role_id != '' AND is_deleted = 0").Find(&roles)
    for _, r := range roles {
        line := fmt.Sprintf("g, %s, %s, *", r.RoleID, r.ParentRoleID)
        persist.LoadPolicyLine(line, m)
    }
}

// 实现 persist.Adapter 接口的其余方法
func (a *CasbinAdapter) SavePolicy(m model.Model) error { return nil }
func (a *CasbinAdapter) AddPolicy(sec string, ptype string, rule []string) error { return nil }
func (a *CasbinAdapter) RemovePolicy(sec string, ptype string, rule []string) error { return nil }
func (a *CasbinAdapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error { return nil }
```

- [ ] **Step 2: 验证编译**

```bash
go build ./internal/adapter/...
```

- [ ] **Step 3: Commit**

```bash
git add internal/adapter/adapter.go
git commit -m "feat: add custom casbin adapter for self-built casbin_rules table"
```

---

### Task 8: JWT 认证服务与中间件

**Files:**
- Create: `internal/service/auth_service.go`
- Create: `internal/middleware/jwt.go`

- [ ] **Step 1: 编写认证服务**

`internal/service/auth_service.go`:

```go
package service

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "rbac-design/internal/model"
)

var JWTSecret = []byte("change-me-in-production")

type Claims struct {
    UserID   string   `json:"user_id"`
    Username string   `json:"username"`
    DepIDs   []string `json:"dep_ids"`
    Roles    []string `json:"roles"`
    jwt.RegisteredClaims
}

func HashPassword(password string) (string, string, error) {
    salt, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return "", "", err
    }
    return string(salt), "bcrypt", nil
}

func CheckPassword(plain, hash string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

func GenerateToken(user *model.User, depIDs, roles []string) (string, error) {
    claims := Claims{
        UserID:   user.UserID,
        Username: user.Username,
        DepIDs:   depIDs,
        Roles:    roles,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(JWTSecret)
}

func ParseToken(tokenStr string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
        return JWTSecret, nil
    })
    if err != nil {
        return nil, err
    }
    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, errors.New("invalid token")
    }
    return claims, nil
}
```

- [ ] **Step 2: 编写 JWT 中间件**

`internal/middleware/jwt.go`:

```go
package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "rbac-design/internal/service"
)

func JWTAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        header := c.GetHeader("Authorization")
        if header == "" || !strings.HasPrefix(header, "Bearer ") {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
            return
        }
        claims, err := service.ParseToken(strings.TrimPrefix(header, "Bearer "))
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            return
        }
        c.Set("claims", claims)
        c.Next()
    }
}
```

- [ ] **Step 3: 验证编译**

```bash
go build ./internal/service/... ./internal/middleware/...
```

- [ ] **Step 4: Commit**

```bash
git add internal/service/auth_service.go internal/middleware/jwt.go
git commit -m "feat: add JWT auth service and middleware"
```

---

### Task 9: Casbin RBAC 中间件

**Files:**
- Create: `internal/middleware/rbac.go`

- [ ] **Step 1: 编写 RBAC 中间件**

`internal/middleware/rbac.go`:

```go
package middleware

import (
    "net/http"

    "github.com/casbin/casbin/v3"
    "github.com/gin-gonic/gin"
    "rbac-design/internal/service"
)

func RBAC(enforcer *casbin.Enforcer) gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, _ := c.MustGet("claims").(*service.Claims)

        obj := c.FullPath()
        act := resolveAction(c.Request.Method)

        dom := resolveDomain(c, claims)

        for _, role := range claims.Roles {
            ok, _ := enforcer.Enforce(role, dom, obj, act)
            if ok {
                c.Next()
                return
            }
        }
        c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
    }
}

func resolveAction(method string) string {
    switch method {
    case "GET":
        return "read"
    case "POST", "PUT", "PATCH":
        return "write"
    case "DELETE":
        return "delete"
    default:
        return "read"
    }
}

func resolveDomain(c *gin.Context, claims *service.Claims) string {
    if depID := c.Param("dep_id"); depID != "" {
        return depID
    }
    if depID := c.Query("domain"); depID != "" {
        return depID
    }
    if len(claims.DepIDs) > 0 {
        return claims.DepIDs[0]
    }
    return "*"
}
```

- [ ] **Step 2: 验证编译**

```bash
go build ./internal/middleware/...
```

- [ ] **Step 3: Commit**

```bash
git add internal/middleware/rbac.go
git commit -m "feat: add casbin rbac enforcement middleware"
```

---

### Task 10: 认证 Handler（登录/登出）

**Files:**
- Create: `internal/handler/auth.go`

- [ ] **Step 1: 编写登录 Handler**

`internal/handler/auth.go`:

```go
package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "rbac-design/internal/db"
    "rbac-design/internal/model"
    "rbac-design/internal/service"
)

type LoginReq struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

func Login(c *gin.Context) {
    var req LoginReq
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }
    var user model.User
    if err := db.GetDB().Where("username = ? AND is_deleted = 0 AND status = 1", req.Username).First(&user).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }
    if !service.CheckPassword(req.Password, user.PasswordHash) {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }

    var deps []model.UserDepartment
    db.GetDB().Where("user_id = ? AND is_deleted = 0", user.UserID).Find(&deps)
    depIDs := make([]string, len(deps))
    for i, d := range deps {
        depIDs[i] = d.DepID
    }

    var roles []model.UserRole
    db.GetDB().Where("user_id = ? AND is_deleted = 0", user.UserID).Find(&roles)
    roleIDs := make([]string, len(roles))
    for i, r := range roles {
        roleIDs[i] = r.RoleID
    }

    token, err := service.GenerateToken(&user, depIDs, roleIDs)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"token": token})
}
```

- [ ] **Step 2: 验证编译**

```bash
go build ./internal/handler/...
```

- [ ] **Step 3: Commit**

```bash
git add internal/handler/auth.go
git commit -m "feat: add login handler with JWT token generation"
```

---

### Task 11: 策略管理服务与 Handler

**Files:**
- Create: `internal/service/permission_service.go`
- Create: `internal/handler/permission.go`

- [ ] **Step 1: 编写策略服务**

`internal/service/permission_service.go`:

```go
package service

import (
    "errors"

    "github.com/casbin/casbin/v3"
    "rbac-design/internal/db"
    "rbac-design/internal/model"
)

type AddPolicyReq struct {
    RoleID     string `json:"role_id" binding:"required"`
    Domain     string `json:"domain" binding:"required"`
    ResCode    string `json:"res_code" binding:"required"`
    ActionCode string `json:"action_code" binding:"required"`
}

func AddPolicy(enforcer *casbin.Enforcer, req AddPolicyReq) error {
    // 校验关联数据存在且未删除
    var count int64
    db.GetDB().Model(&model.Role{}).Where("role_id = ? AND is_deleted = 0", req.RoleID).Count(&count)
    if count == 0 {
        return errors.New("role not found")
    }
    db.GetDB().Model(&model.Resource{}).Where("res_code = ? AND is_deleted = 0", req.ResCode).Count(&count)
    if count == 0 {
        return errors.New("resource not found")
    }
    db.GetDB().Model(&model.Action{}).Where("action_code = ? AND is_deleted = 0", req.ActionCode).Count(&count)
    if count == 0 {
        return errors.New("action not found")
    }

    rule := model.CasbinRule{
        Ptype:      "p",
        RoleID:     req.RoleID,
        Domain:     req.Domain,
        ResCode:    req.ResCode,
        ActionCode: req.ActionCode,
    }
    if err := db.GetDB().Create(&rule).Error; err != nil {
        return err
    }
    return enforcer.LoadPolicy()
}

func RemovePolicy(enforcer *casbin.Enforcer, ruleID string) error {
    if err := db.GetDB().Delete(&model.CasbinRule{}, ruleID).Error; err != nil {
        return err
    }
    return enforcer.LoadPolicy()
}

func ListPolicies(roleID string) ([]model.CasbinRule, error) {
    var rules []model.CasbinRule
    q := db.GetDB().Model(&model.CasbinRule{})
    if roleID != "" {
        q = q.Where("role_id = ?", roleID)
    }
    if err := q.Find(&rules).Error; err != nil {
        return nil, err
    }
    return rules, nil
}
```

- [ ] **Step 2: 编写策略 Handler**

`internal/handler/permission.go`:

```go
package handler

import (
    "net/http"

    "github.com/casbin/casbin/v3"
    "github.com/gin-gonic/gin"
    "rbac-design/internal/service"
)

var enforcerInstance *casbin.Enforcer

func SetEnforcer(e *casbin.Enforcer) {
    enforcerInstance = e
}

func AddPolicy(c *gin.Context) {
    var req service.AddPolicyReq
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := service.AddPolicy(enforcerInstance, req); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"message": "policy added"})
}

func RemovePolicy(c *gin.Context) {
    ruleID := c.Param("id")
    if err := service.RemovePolicy(enforcerInstance, ruleID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "policy removed"})
}

func ListPolicies(c *gin.Context) {
    roleID := c.Query("role_id")
    rules, err := service.ListPolicies(roleID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, rules)
}
```

- [ ] **Step 3: 验证编译**

```bash
go build ./internal/service/... ./internal/handler/...
```

- [ ] **Step 4: Commit**

```bash
git add internal/service/permission_service.go internal/handler/permission.go
git commit -m "feat: add policy management service and handler"
```

---

### Task 12: 用户与角色 CRUD Handler

**Files:**
- Create: `internal/handler/user.go`
- Create: `internal/handler/role.go`

- [ ] **Step 1: 编写用户 CRUD Handler**

`internal/handler/user.go`:

```go
package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "rbac-design/internal/db"
    "rbac-design/internal/model"
    "rbac-design/internal/service"
)

func CreateUser(c *gin.Context) {
    var req struct {
        Username string `json:"username" binding:"required"`
        UserName string `json:"user_name"`
        Email    string `json:"email" binding:"required"`
        Phone    string `json:"phone"`
        Password string `json:"password" binding:"required"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    hash, algo, err := service.HashPassword(req.Password)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "hash failed"})
        return
    }
    user := model.User{
        UserID:       "usr_" + req.Username,
        Username:     req.Username,
        UserName:     req.UserName,
        Email:        req.Email,
        Phone:        req.Phone,
        PasswordHash: hash,
        PasswordSalt: "",
        PasswordAlgo: algo,
    }
    if err := db.GetDB().Create(&user).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, user)
}

func ListUsers(c *gin.Context) {
    var users []model.User
    db.GetDB().Where("is_deleted = 0").Find(&users)
    c.JSON(http.StatusOK, users)
}
```

- [ ] **Step 2: 编写角色 CRUD Handler**

`internal/handler/role.go`:

```go
package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "rbac-design/internal/db"
    "rbac-design/internal/model"
)

func CreateRole(c *gin.Context) {
    var req struct {
        RoleID       string `json:"role_id" binding:"required"`
        RoleName     string `json:"role_name" binding:"required"`
        ParentRoleID string `json:"parent_role_id"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    role := model.Role{
        RoleID:       req.RoleID,
        RoleName:     req.RoleName,
        ParentRoleID: req.ParentRoleID,
    }
    if err := db.GetDB().Create(&role).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, role)
}

func ListRoles(c *gin.Context) {
    var roles []model.Role
    db.GetDB().Where("is_deleted = 0").Find(&roles)
    c.JSON(http.StatusOK, roles)
}
```

- [ ] **Step 3: 验证编译**

```bash
go build ./internal/handler/...
```

- [ ] **Step 4: Commit**

```bash
git add internal/handler/user.go internal/handler/role.go
git commit -m "feat: add user and role CRUD handlers"
```

---

### Task 13: 资源与菜单 Handler

**Files:**
- Create: `internal/handler/resource.go`
- Create: `internal/handler/menu.go`
- Create: `internal/service/menu_service.go`

- [ ] **Step 1: 编写资源 Handler**

`internal/handler/resource.go`:

```go
package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "rbac-design/internal/db"
    "rbac-design/internal/model"
)

func CreateResource(c *gin.Context) {
    var res model.Resource
    if err := c.ShouldBindJSON(&res); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := db.GetDB().Create(&res).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, res)
}

func ListResources(c *gin.Context) {
    var list []model.Resource
    db.GetDB().Where("is_deleted = 0").Find(&list)
    c.JSON(http.StatusOK, list)
}
```

- [ ] **Step 2: 编写菜单服务**

`internal/service/menu_service.go`:

```go
package service

import (
    "rbac-design/internal/db"
    "rbac-design/internal/model"
)

type MenuNode struct {
    MenuCode  string      `json:"menu_code"`
    MenuName  string      `json:"menu_name"`
    Icon      string      `json:"icon"`
    Route     string      `json:"route"`
    SortOrder int         `json:"sort_order"`
    Children  []*MenuNode `json:"children"`
}

func BuildMenuTree() []*MenuNode {
    var menus []model.Menu
    db.GetDB().Where("is_deleted = 0 AND is_visible = 1").Find(&menus)

    var hierarchy []model.MenuHierarchy
    db.GetDB().Where("is_deleted = 0 AND is_visible = 1").Order("sort_order asc").Find(&hierarchy)

    menuMap := make(map[string]*MenuNode)
    for _, m := range menus {
        menuMap[m.MenuCode] = &MenuNode{
            MenuCode: m.MenuCode,
            MenuName: m.MenuName,
            Icon:     m.Icon,
            Route:    m.Route,
        }
    }

    var roots []*MenuNode
    for _, h := range hierarchy {
        node, ok := menuMap[h.MenuCode]
        if !ok {
            continue
        }
        node.SortOrder = h.SortOrder
        if h.ParentMenuCode == "" {
            roots = append(roots, node)
        } else if parent, ok := menuMap[h.ParentMenuCode]; ok {
            parent.Children = append(parent.Children, node)
        }
    }
    return roots
}
```

- [ ] **Step 3: 编写菜单 Handler**

`internal/handler/menu.go`:

```go
package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "rbac-design/internal/db"
    "rbac-design/internal/model"
    "rbac-design/internal/service"
)

func CreateMenu(c *gin.Context) {
    var menu model.Menu
    if err := c.ShouldBindJSON(&menu); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := db.GetDB().Create(&menu).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, menu)
}

func CreateMenuHierarchy(c *gin.Context) {
    var h model.MenuHierarchy
    if err := c.ShouldBindJSON(&h); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := db.GetDB().Create(&h).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, h)
}

func GetMenuTree(c *gin.Context) {
    tree := service.BuildMenuTree()
    c.JSON(http.StatusOK, tree)
}
```

- [ ] **Step 4: 验证编译**

```bash
go build ./internal/... 
```

- [ ] **Step 5: Commit**

```bash
git add internal/handler/resource.go internal/handler/menu.go internal/service/menu_service.go
git commit -m "feat: add resource, menu handler and menu tree service"
```

---

### Task 14: 主入口 main.go — 全量集成

**Files:**
- Create: `main.go`

- [ ] **Step 1: 编写 main.go**

`main.go`:

```go
package main

import (
    "log"

    "github.com/casbin/casbin/v3"
    "github.com/gin-gonic/gin"
    "rbac-design/internal/adapter"
    "rbac-design/internal/db"
    "rbac-design/internal/handler"
    "rbac-design/internal/middleware"
)

func main() {
    // 数据库
    if err := db.Init("rbac.db"); err != nil {
        log.Fatal(err)
    }
    if err := db.AutoMigrate(); err != nil {
        log.Fatal(err)
    }

    // Casbin
    casbinAdapter := adapter.New(db.GetDB())
    enforcer, err := casbin.NewEnforcer("model.conf", casbinAdapter)
    if err != nil {
        log.Fatal(err)
    }
    handler.SetEnforcer(enforcer)

    // Gin 路由
    r := gin.Default()

    // 公开路由
    r.POST("/api/login", handler.Login)

    // 受保护路由
    api := r.Group("/api")
    api.Use(middleware.JWTAuth())
    api.Use(middleware.RBAC(enforcer))
    {
        // 用户管理
        api.GET("/users", handler.ListUsers)
        api.POST("/users", handler.CreateUser)

        // 角色管理
        api.GET("/roles", handler.ListRoles)
        api.POST("/roles", handler.CreateRole)

        // 资源管理
        api.GET("/resources", handler.ListResources)
        api.POST("/resources", handler.CreateResource)

        // 策略管理
        api.GET("/permissions", handler.ListPolicies)
        api.POST("/permissions", handler.AddPolicy)
        api.DELETE("/permissions/:id", handler.RemovePolicy)

        // 菜单管理
        api.POST("/menus", handler.CreateMenu)
        api.POST("/menu-hierarchy", handler.CreateMenuHierarchy)
        api.GET("/menu-tree", handler.GetMenuTree)
    }

    log.Println("server running on :8080")
    r.Run(":8080")
}
```

- [ ] **Step 2: 编译验证**

```bash
go build -o rbac-server .
```

- [ ] **Step 3: Commit**

```bash
git add main.go
git commit -m "feat: add main entry point with full integration wiring"
```

---

### Task 15: 种子数据与端到端验证

**Files:**
- Create: `cmd/seed/main.go`

- [ ] **Step 1: 编写种子数据脚本**

`cmd/seed/main.go`:

```go
package main

import (
    "log"

    "rbac-design/internal/db"
    "rbac-design/internal/model"
    "rbac-design/internal/service"
)

func main() {
    if err := db.Init("rbac.db"); err != nil {
        log.Fatal(err)
    }
    if err := db.AutoMigrate(); err != nil {
        log.Fatal(err)
    }

    // 部门
    db.GetDB().Create(&model.Department{DepID: "dept_all", DepName: "总公司"})
    db.GetDB().Create(&model.Department{DepID: "dept_001", DepName: "研发部", ParentDepID: "dept_all"})

    // Action
    db.GetDB().Create(&model.Action{ActionCode: "read", ActionName: "查看"})
    db.GetDB().Create(&model.Action{ActionCode: "write", ActionName: "编辑"})
    db.GetDB().Create(&model.Action{ActionCode: "delete", ActionName: "删除"})

    // 资源
    db.GetDB().Create(&model.Resource{ResCode: "/api/users", ResName: "用户管理", ResType: "api"})
    db.GetDB().Create(&model.Resource{ResCode: "/api/roles", ResName: "角色管理", ResType: "api"})
    db.GetDB().Create(&model.Resource{ResCode: "/api/permissions", ResName: "权限管理", ResType: "api"})

    // 角色
    db.GetDB().Create(&model.Role{RoleID: "admin", RoleName: "管理员"})
    db.GetDB().Create(&model.Role{RoleID: "editor", RoleName: "编辑者", ParentRoleID: "viewer"})
    db.GetDB().Create(&model.Role{RoleID: "viewer", RoleName: "观察者"})

    // 策略 — admin 全局权限
    db.GetDB().Create(&model.CasbinRule{Ptype: "p", RoleID: "admin", Domain: "*", ResCode: "/api/users", ActionCode: "read"})
    db.GetDB().Create(&model.CasbinRule{Ptype: "p", RoleID: "admin", Domain: "*", ResCode: "/api/users", ActionCode: "write"})
    db.GetDB().Create(&model.CasbinRule{Ptype: "p", RoleID: "admin", Domain: "*", ResCode: "/api/roles", ActionCode: "read"})
    db.GetDB().Create(&model.CasbinRule{Ptype: "p", RoleID: "admin", Domain: "*", ResCode: "/api/permissions", ActionCode: "read"})

    // 用户
    hash, _, _ := service.HashPassword("admin123")
    db.GetDB().Create(&model.User{
        UserID: "usr_admin", Username: "admin", UserName: "管理员",
        Email: "admin@example.com", PasswordHash: hash, PasswordAlgo: "bcrypt",
        AlgoVersion: 1,
    })

    // 关联
    db.GetDB().Create(&model.UserDepartment{UserID: "usr_admin", DepID: "dept_all"})
    db.GetDB().Create(&model.UserRole{UserID: "usr_admin", RoleID: "admin"})

    // 菜单
    db.GetDB().Create(&model.Menu{MenuCode: "dashboard", MenuName: "仪表盘", Icon: "dashboard", Route: "/dashboard"})
    db.GetDB().Create(&model.Menu{MenuCode: "user_mgmt", MenuName: "用户管理", Icon: "users", Route: "/users", ResCode: "/api/users"})
    db.GetDB().Create(&model.MenuHierarchy{ParentMenuCode: "", MenuCode: "dashboard", SortOrder: 1})
    db.GetDB().Create(&model.MenuHierarchy{ParentMenuCode: "", MenuCode: "user_mgmt", SortOrder: 2})

    log.Println("seed data inserted")
}
```

- [ ] **Step 2: 启动服务并测试**

```bash
go run main.go &
sleep 2

# 登录获取 token
TOKEN=$(curl -s -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' | jq -r '.token')
echo "Token: $TOKEN"

# 测试鉴权 — 访问用户列表
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/users | jq

# 测试菜单树
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/menu-tree | jq

# 清理
kill %1
```

- [ ] **Step 3: Commit**

```bash
git add cmd/seed/main.go
git commit -m "feat: add seed data script and e2e verification"
```

---

## 验收标准

执行 Task 15 的测试命令后，预期输出：

1. **登录成功**：返回 JWT token 字符串
2. **GET /api/users**：返回包含 `usr_admin` 的用户列表
3. **GET /api/menu-tree**：返回含 `dashboard` 和 `user_mgmt` 的树形结构
4. **未授权访问**：不带 token 访问受保护接口返回 401
5. **权限不足**：带 viewer 角色 token 访问 `POST /api/users` 返回 403
