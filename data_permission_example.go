package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	_ "github.com/lib/pq"
)

// 用户信息结构
type User struct {
	ID       int      `json:"id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	DeptID   int      `json:"dept_id"`
	DeptPath string   `json:"dept_path"` // 部门层级路径，如 "/1/2/3"
}

// JWT Claims
type Claims struct {
	UserID   int      `json:"user_id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	DeptID   int      `json:"dept_id"`
	DeptPath string   `json:"dept_path"`
	jwt.RegisteredClaims
}

// 数据权限上下文
type DataPermissionContext struct {
	UserID   int
	Roles    []string
	DeptID   int
	DeptPath string
}

// 权限管理器
type PermissionManager struct {
	enforcer *casbin.Enforcer
	db       *sql.DB
}

// 初始化权限管理器
func NewPermissionManager(db *sql.DB) (*PermissionManager, error) {
	// 初始化Casbin (这里简化，实际应该从配置文件加载)
	enforcer, err := casbin.NewEnforcer("rbac_model.conf", "rbac_policy.csv")
	if err != nil {
		return nil, err
	}

	return &PermissionManager{
		enforcer: enforcer,
		db:       db,
	}, nil
}

// 数据权限类型
type DataScope int

const (
	DataScopeAll      DataScope = 1 // 全部数据权限
	DataScopeDept     DataScope = 2 // 部门数据权限
	DataScopeDeptSub  DataScope = 3 // 部门及以下数据权限
	DataScopeSelf     DataScope = 4 // 仅本人数据权限
	DataScopeCustom   DataScope = 5 // 自定义数据权限
)

// 获取用户的数据权限范围
func (pm *PermissionManager) GetDataScope(ctx context.Context, userID int, resource string) (DataScope, []int, error) {
	// 查询用户的数据权限配置
	query := `
		SELECT data_scope, dept_ids 
		FROM user_data_permissions 
		WHERE user_id = ? AND resource = ?
	`
	
	var scope int
	var deptIDs string
	err := pm.db.QueryRowContext(ctx, query, userID, resource).Scan(&scope, &deptIDs)
	if err != nil {
		if err == sql.ErrNoRows {
			// 默认只能看自己的数据
			return DataScopeSelf, []int{}, nil
		}
		return 0, nil, err
	}

	var allowedDeptIDs []int
	if deptIDs != "" {
		for _, idStr := range strings.Split(deptIDs, ",") {
			if id, err := strconv.Atoi(strings.TrimSpace(idStr)); err == nil {
				allowedDeptIDs = append(allowedDeptIDs, id)
			}
		}
	}

	return DataScope(scope), allowedDeptIDs, nil
}

// 构建数据权限SQL条件
func (pm *PermissionManager) BuildDataPermissionSQL(ctx *DataPermissionContext, tableName, resource string) (string, []interface{}, error) {
	scope, deptIDs, err := pm.GetDataScope(context.Background(), ctx.UserID, resource)
	if err != nil {
		return "", nil, err
	}

	var condition string
	var args []interface{}

	switch scope {
	case DataScopeAll:
		// 无限制
		return "", nil, nil
		
	case DataScopeSelf:
		// 只能查看自己创建的数据
		condition = fmt.Sprintf("%s.create_user_id = ?", tableName)
		args = append(args, ctx.UserID)
		
	case DataScopeDept:
		// 只能查看本部门数据
		condition = fmt.Sprintf("%s.dept_id = ?", tableName)
		args = append(args, ctx.DeptID)
		
	case DataScopeDeptSub:
		// 可以查看本部门及子部门数据
		condition = fmt.Sprintf("%s.dept_path LIKE ?", tableName)
		args = append(args, ctx.DeptPath+"%")
		
	case DataScopeCustom:
		// 自定义部门权限
		if len(deptIDs) > 0 {
			placeholders := strings.Repeat("?,", len(deptIDs))
			placeholders = placeholders[:len(placeholders)-1] // 移除最后的逗号
			condition = fmt.Sprintf("%s.dept_id IN (%s)", tableName, placeholders)
			for _, deptID := range deptIDs {
				args = append(args, deptID)
			}
		} else {
			// 没有配置自定义部门，默认只能看自己的
			condition = fmt.Sprintf("%s.create_user_id = ?", tableName)
			args = append(args, ctx.UserID)
		}
	}

	return condition, args, nil
}

// JWT中间件
func JWTAuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" || !strings.HasPrefix(tokenString, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing or invalid token"})
			c.Abort()
			return
		}

		tokenString = tokenString[7:] // 移除 "Bearer " 前缀

		token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(*Claims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		// 将用户信息存储到上下文
		c.Set("user", &User{
			ID:       claims.UserID,
			Username: claims.Username,
			Roles:    claims.Roles,
			DeptID:   claims.DeptID,
			DeptPath: claims.DeptPath,
		})

		c.Next()
	}
}

// 数据权限中间件
func DataPermissionMiddleware(pm *PermissionManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found in context"})
			c.Abort()
			return
		}

		u := user.(*User)
		
		// 创建数据权限上下文
		dataCtx := &DataPermissionContext{
			UserID:   u.ID,
			Roles:    u.Roles,
			DeptID:   u.DeptID,
			DeptPath: u.DeptPath,
		}

		c.Set("data_permission", dataCtx)
		c.Next()
	}
}

// 功能权限检查中间件
func RequirePermission(pm *PermissionManager, resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			c.Abort()
			return
		}

		u := user.(*User)
		
		// 检查用户是否有权限
		hasPermission := false
		for _, role := range u.Roles {
			if allowed, err := pm.enforcer.Enforce(role, resource, action); err == nil && allowed {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// 订单结构示例
type Order struct {
	ID           int       `json:"id"`
	OrderNo      string    `json:"order_no"`
	CustomerName string    `json:"customer_name"`
	Amount       float64   `json:"amount"`
	Status       string    `json:"status"`
	DeptID       int       `json:"dept_id"`
	DeptPath     string    `json:"dept_path"`
	CreateUserID int       `json:"create_user_id"`
	CreateTime   time.Time `json:"create_time"`
}

// 订单服务
type OrderService struct {
	db *sql.DB
	pm *PermissionManager
}

// 查询订单列表（带数据权限）
func (os *OrderService) GetOrders(ctx *DataPermissionContext, page, size int) ([]Order, int, error) {
	// 构建数据权限SQL条件
	whereCondition, args, err := os.pm.BuildDataPermissionSQL(ctx, "o", "order")
	if err != nil {
		return nil, 0, err
	}

	// 构建查询SQL
	baseSQL := `
		SELECT o.id, o.order_no, o.customer_name, o.amount, o.status, 
		       o.dept_id, o.dept_path, o.create_user_id, o.create_time
		FROM orders o
	`
	
	countSQL := "SELECT COUNT(*) FROM orders o"
	
	if whereCondition != "" {
		baseSQL += " WHERE " + whereCondition
		countSQL += " WHERE " + whereCondition
	}
	
	// 添加分页
	baseSQL += " ORDER BY o.create_time DESC LIMIT ? OFFSET ?"
	args = append(args, size, (page-1)*size)

	// 查询总数
	var total int
	countArgs := args[:len(args)-2] // 移除分页参数
	err = os.db.QueryRow(countSQL, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 查询数据
	rows, err := os.db.Query(baseSQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var order Order
		err := rows.Scan(
			&order.ID, &order.OrderNo, &order.CustomerName, &order.Amount,
			&order.Status, &order.DeptID, &order.DeptPath, &order.CreateUserID,
			&order.CreateTime,
		)
		if err != nil {
			return nil, 0, err
		}
		orders = append(orders, order)
	}

	return orders, total, nil
}

// API处理器
func setupRoutes(r *gin.Engine, pm *PermissionManager, orderService *OrderService) {
	api := r.Group("/api/v1")
	api.Use(JWTAuthMiddleware("your-secret-key"))
	api.Use(DataPermissionMiddleware(pm))

	// 订单相关路由
	orders := api.Group("/orders")
	{
		// 查询订单列表 - 需要订单查看权限
		orders.GET("", RequirePermission(pm, "order", "read"), func(c *gin.Context) {
			dataCtx, _ := c.Get("data_permission")
			ctx := dataCtx.(*DataPermissionContext)

			page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
			size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

			orders, total, err := orderService.GetOrders(ctx, page, size)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 0,
				"data": gin.H{
					"list":  orders,
					"total": total,
					"page":  page,
					"size":  size,
				},
			})
		})

		// 创建订单 - 需要订单创建权限
		orders.POST("", RequirePermission(pm, "order", "create"), func(c *gin.Context) {
			// 创建订单逻辑
			c.JSON(http.StatusOK, gin.H{"message": "Order created"})
		})

		// 更新订单 - 需要订单更新权限
		orders.PUT("/:id", RequirePermission(pm, "order", "update"), func(c *gin.Context) {
			// 更新订单逻辑，需要检查数据权限
			c.JSON(http.StatusOK, gin.H{"message": "Order updated"})
		})

		// 删除订单 - 需要订单删除权限
		orders.DELETE("/:id", RequirePermission(pm, "order", "delete"), func(c *gin.Context) {
			// 删除订单逻辑，需要检查数据权限
			c.JSON(http.StatusOK, gin.H{"message": "Order deleted"})
		})
	}
}

func main() {
	// 初始化数据库连接
	db, err := sql.Open("postgres", "your-database-connection-string")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// 初始化权限管理器
	pm, err := NewPermissionManager(db)
	if err != nil {
		log.Fatal("Failed to initialize permission manager:", err)
	}

	// 初始化订单服务
	orderService := &OrderService{
		db: db,
		pm: pm,
	}

	// 初始化Gin路由
	r := gin.Default()
	setupRoutes(r, pm, orderService)

	// 启动服务器
	log.Println("Server starting on :8080")
	r.Run(":8080")
}

// 生成JWT Token的辅助函数
func GenerateToken(user *User, secret string) (string, error) {
	claims := Claims{
		UserID:   user.ID,
		Username: user.Username,
		Roles:    user.Roles,
		DeptID:   user.DeptID,
		DeptPath: user.DeptPath,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}