# Go数据权限控制实现方案

这是一个完整的Go语言数据权限控制实现示例，展示了如何在企业级应用中实现细粒度的数据权限管理。

## 核心特性

### 1. 多层次权限控制
- **功能权限**: 控制用户能否访问特定的API端点
- **数据权限**: 控制用户能访问哪些数据记录
- **字段权限**: 控制用户能看到哪些字段（可扩展）
- **操作权限**: 控制用户能执行哪些操作（增删改查）

### 2. 灵活的数据权限范围
- **全部数据权限**: 可以访问所有数据
- **部门数据权限**: 只能访问本部门数据
- **部门及子部门权限**: 可以访问本部门及下级部门数据
- **仅本人数据权限**: 只能访问自己创建的数据
- **自定义数据权限**: 可以指定特定的部门列表

### 3. 基于RBAC的权限模型
使用Casbin实现基于角色的访问控制：
- 用户 -> 角色 -> 权限
- 支持角色继承和层级结构
- 灵活的策略配置

## 项目结构

```
/workspace/
├── data_permission_example.go  # 主要实现代码
├── database_schema.sql         # 数据库表结构
├── rbac_model.conf            # Casbin RBAC模型配置
├── rbac_policy.csv            # Casbin策略配置
├── go.mod                     # Go模块依赖
└── README.md                  # 项目说明
```

## 技术栈

- **Web框架**: Gin
- **权限管理**: Casbin
- **身份认证**: JWT
- **数据库**: PostgreSQL (可替换为其他数据库)
- **ORM**: 原生SQL (可替换为GORM等ORM)

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 设置数据库

```bash
# 创建PostgreSQL数据库
createdb data_permission_demo

# 执行数据库初始化脚本
psql -d data_permission_demo -f database_schema.sql
```

### 3. 修改数据库连接

在 `data_permission_example.go` 中修改数据库连接字符串：

```go
db, err := sql.Open("postgres", "host=localhost port=5432 user=your_user password=your_password dbname=data_permission_demo sslmode=disable")
```

### 4. 运行应用

```bash
go run data_permission_example.go
```

### 5. 测试API

```bash
# 获取JWT Token (需要实现登录接口)
# 这里需要根据实际需求实现登录逻辑

# 查询订单列表
curl -H "Authorization: Bearer your_jwt_token" \
     "http://localhost:8080/api/v1/orders?page=1&size=10"
```

## 核心实现原理

### 1. JWT身份认证

```go
// JWT中包含用户的基本信息和权限上下文
type Claims struct {
    UserID   int      `json:"user_id"`
    Username string   `json:"username"`
    Roles    []string `json:"roles"`
    DeptID   int      `json:"dept_id"`
    DeptPath string   `json:"dept_path"` // 部门层级路径
    jwt.RegisteredClaims
}
```

### 2. 数据权限SQL构建

系统根据用户的数据权限配置，动态构建SQL的WHERE条件：

```go
// 示例：构建部门及子部门权限的SQL条件
condition = fmt.Sprintf("%s.dept_path LIKE ?", tableName)
args = append(args, ctx.DeptPath+"%")
```

### 3. 中间件架构

- **JWT认证中间件**: 验证Token并提取用户信息
- **数据权限中间件**: 构建数据权限上下文
- **功能权限中间件**: 检查用户是否有权限访问特定功能

### 4. 权限检查流程

```
请求 -> JWT认证 -> 功能权限检查 -> 数据权限过滤 -> 返回结果
```

## 数据库设计

### 核心表结构

1. **users**: 用户表，包含部门信息和层级路径
2. **departments**: 部门表，支持树形结构
3. **roles**: 角色表
4. **permissions**: 权限表
5. **user_data_permissions**: 用户数据权限配置表
6. **orders**: 业务数据表示例

### 部门层级设计

使用路径字符串存储部门层级关系：
- 根部门: `/1`
- 子部门: `/1/2`
- 孙部门: `/1/2/3`

这种设计便于使用LIKE查询实现"部门及子部门"权限。

## 扩展功能

### 1. 字段权限控制

可以扩展实现字段级权限控制：

```go
// 根据用户权限过滤返回字段
func FilterFields(data interface{}, userRoles []string) interface{} {
    // 实现字段过滤逻辑
}
```

### 2. 缓存优化

对于高频访问的权限检查，可以添加Redis缓存：

```go
// 缓存用户权限信息
func CacheUserPermissions(userID int, permissions []string) {
    // 实现缓存逻辑
}
```

### 3. 审计日志

记录所有权限相关的操作：

```go
// 记录数据访问日志
func LogDataAccess(userID int, resource string, action string, recordIDs []int) {
    // 实现审计日志
}
```

## 最佳实践

### 1. 安全原则
- 默认拒绝：没有明确授权的操作都应该被拒绝
- 最小权限：只授予完成工作所需的最小权限
- 权限分离：功能权限和数据权限分开管理

### 2. 性能优化
- 权限信息缓存：将用户权限信息缓存到Redis
- SQL优化：确保权限相关字段有合适的索引
- 批量权限检查：避免在循环中进行权限检查

### 3. 可维护性
- 配置化管理：权限配置应该可以通过管理界面进行配置
- 权限继承：合理使用角色继承减少配置复杂度
- 文档完善：权限设计应该有完整的文档说明

## 注意事项

1. **数据库性能**: 大量数据时，权限过滤可能影响查询性能，需要合理设计索引
2. **缓存一致性**: 使用缓存时要注意权限变更后的缓存更新
3. **安全性**: JWT密钥要妥善保管，建议使用环境变量
4. **扩展性**: 权限模型设计要考虑未来的扩展需求

## 贡献

欢迎提交Issue和Pull Request来改进这个项目。

## 许可证

MIT License