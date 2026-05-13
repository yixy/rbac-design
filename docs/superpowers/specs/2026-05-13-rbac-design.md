# RBAC 权限系统设计

## 概述

基于 Casbin 的 RBAC (Role-Based Access Control) 内部权限模块，技术栈 Go + SQLite3 + GORM + Gin。

## 选型理由

- **Casbin RBAC with domains**：domains 承担部门数据域角色，实现行级数据权限
- **自建 casbin_rules 表**：保留权限数据 SQL 查询能力，通过适配器桥接 Casbin
- **JWT 承载身份**：减少鉴权时的数据库查询
- **方案 A（最小增强型）**：在需求表结构基础上补 action 枚举、角色继承、域隔离，不过度设计

## Casbin 模型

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

| 维度 | 含义 | 示例 |
|------|------|------|
| sub | 角色标识 | admin, editor, viewer |
| dom | 部门/数据域 | dept_001, * (全局) |
| obj | 资源标识 | /api/users, /menu/dashboard |
| act | 操作类型 | read, write, delete |

## 数据库表结构

### 用户身份层

```sql
CREATE TABLE users (
    user_id        TEXT PRIMARY KEY,
    username       TEXT NOT NULL UNIQUE,
    user_name      TEXT NOT NULL DEFAULT '',
    email          TEXT NOT NULL UNIQUE,
    phone          TEXT DEFAULT '',
    password_hash  TEXT NOT NULL,
    password_salt  TEXT NOT NULL,
    password_algo  TEXT NOT NULL DEFAULT 'bcrypt',
    algo_version   INTEGER NOT NULL DEFAULT 1,
    status         INTEGER NOT NULL DEFAULT 1,
    is_deleted     INTEGER NOT NULL DEFAULT 0,
    created_at     TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at     TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE departments (
    dep_id        TEXT PRIMARY KEY,
    dep_name      TEXT NOT NULL,
    dep_email     TEXT DEFAULT '',
    parent_dep_id TEXT DEFAULT '',
    is_deleted    INTEGER NOT NULL DEFAULT 0,
    created_at    TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE user_departments (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    TEXT NOT NULL REFERENCES users(user_id),
    dep_id     TEXT NOT NULL REFERENCES departments(dep_id),
    is_deleted INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE(user_id, dep_id)
);
```

### 权限策略层

```sql
CREATE TABLE roles (
    role_id        TEXT PRIMARY KEY,
    role_name      TEXT NOT NULL,
    parent_role_id TEXT DEFAULT '',
    is_deleted     INTEGER NOT NULL DEFAULT 0,
    created_at     TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at     TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE user_roles (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    TEXT NOT NULL REFERENCES users(user_id),
    role_id    TEXT NOT NULL REFERENCES roles(role_id),
    is_deleted INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE(user_id, role_id)
);

CREATE TABLE resources (
    res_code    TEXT PRIMARY KEY,
    res_name    TEXT NOT NULL,
    res_type    TEXT NOT NULL DEFAULT 'api',
    description TEXT DEFAULT '',
    is_deleted  INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE actions (
    action_code TEXT PRIMARY KEY,
    action_name TEXT NOT NULL,
    is_deleted  INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE casbin_rules (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    ptype        TEXT NOT NULL DEFAULT 'p',
    role_id      TEXT NOT NULL DEFAULT '',
    domain       TEXT NOT NULL DEFAULT '',
    res_code     TEXT NOT NULL DEFAULT '',
    action_code  TEXT NOT NULL DEFAULT '',
    extra1       TEXT DEFAULT '',
    extra2       TEXT DEFAULT ''
);
```

### 菜单展示层

```sql
CREATE TABLE menus (
    menu_code   TEXT PRIMARY KEY,
    menu_name   TEXT NOT NULL,
    icon        TEXT DEFAULT '',
    route       TEXT DEFAULT '',
    res_code    TEXT DEFAULT '',
    contact     TEXT DEFAULT '',
    copyright   TEXT DEFAULT '',
    is_visible  INTEGER NOT NULL DEFAULT 1,
    is_deleted  INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE menu_hierarchy (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_menu_code TEXT NOT NULL DEFAULT '',
    menu_code        TEXT NOT NULL,
    sort_order       INTEGER NOT NULL DEFAULT 0,
    is_visible       INTEGER NOT NULL DEFAULT 1,
    is_deleted       INTEGER NOT NULL DEFAULT 0,
    created_at       TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at       TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE(parent_menu_code, menu_code)
);
```

## 适配器设计

自定义 Casbin 适配器，实现 `persist.Adapter` 接口。

- `LoadPolicy()`: 从 casbin_rules 表加载所有策略；额外读取 roles 表将 parent_role_id 转为 `g` grouping 注入
- 策略变更路径：业务 API → casbin_rules 表 → `enforcer.LoadPolicy()` 重载
- 校验逻辑：写入前校验 role_id、res_code、action_code 是否存在于对应表中

## 鉴权中间件

### JWT Claims

```go
type Claims struct {
    UserID   string   `json:"user_id"`
    Username string   `json:"username"`
    DepIDs   []string `json:"dep_ids"`
    Roles    []string `json:"roles"`
    jwt.RegisteredClaims
}
```

### 中间件链

Request → JWT 解析（身份）→ Casbin Enforce（鉴权）→ 业务 Handler

- HTTP Method → Action 映射：GET→read, POST/PUT/PATCH→write, DELETE→delete
- Domain 策略：优先取路径参数 `dep_id`，其次查询参数 `domain`，默认用户主部门
- 遍历用户所有 roles，任一命中即通过

## 项目结构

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
└── docs/
    └── superpowers/
        └── specs/
            └── 2026-05-13-rbac-design.md
```

## 核心依赖

- github.com/casbin/casbin/v3
- github.com/gin-gonic/gin
- github.com/golang-jwt/jwt/v5
- gorm.io/gorm + gorm.io/driver/sqlite

## 需求对照

| 需求项 | 对应设计 |
|--------|----------|
| 用户信息表 | users 表 |
| 部门信息表 | departments 表 |
| 用户部门关系表 | user_departments 表 |
| 角色定义表 | roles 表（增加 parent_role_id 支持继承） |
| 用户角色关系表 | user_roles 表 |
| 资源定义表 | resources 表（区分 api/menu/button/data 类型） |
| 权限定义表 | casbin_rules 表（角色-资源-操作-域） |
| 菜单定义表 | menus 表 |
| 菜单层级定义表 | menu_hierarchy 表 |
| 软删除和审计字段 | 全部表含 is_deleted、created_at、updated_at |
| 操作枚举 | actions 表（新增，需求未提及但 RBAC 必需） |
