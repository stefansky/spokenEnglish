-- 数据权限相关数据库表结构

-- 用户表
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(100),
    dept_id INTEGER,
    dept_path VARCHAR(500), -- 部门层级路径，如 "/1/2/3"
    status INTEGER DEFAULT 1, -- 1:正常 0:禁用
    create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 部门表
CREATE TABLE departments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    parent_id INTEGER DEFAULT 0,
    path VARCHAR(500), -- 层级路径，如 "/1/2/3"
    level INTEGER DEFAULT 1,
    sort_order INTEGER DEFAULT 0,
    status INTEGER DEFAULT 1,
    create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 角色表
CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    status INTEGER DEFAULT 1,
    create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 权限表
CREATE TABLE permissions (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    code VARCHAR(100) UNIQUE NOT NULL,
    resource VARCHAR(50) NOT NULL, -- 资源名称，如 order, user
    action VARCHAR(50) NOT NULL,   -- 操作名称，如 read, create, update, delete
    description TEXT,
    status INTEGER DEFAULT 1,
    create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 用户角色关联表
CREATE TABLE user_roles (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    role_id INTEGER NOT NULL,
    create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    UNIQUE(user_id, role_id)
);

-- 角色权限关联表
CREATE TABLE role_permissions (
    id SERIAL PRIMARY KEY,
    role_id INTEGER NOT NULL,
    permission_id INTEGER NOT NULL,
    create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE,
    UNIQUE(role_id, permission_id)
);

-- 用户数据权限表
CREATE TABLE user_data_permissions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    resource VARCHAR(50) NOT NULL, -- 资源名称，如 order, user
    data_scope INTEGER NOT NULL,   -- 数据权限范围：1全部 2部门 3部门及子部门 4仅本人 5自定义
    dept_ids TEXT,                 -- 自定义部门ID列表，逗号分隔
    create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(user_id, resource)
);

-- 角色数据权限表（角色级别的数据权限配置）
CREATE TABLE role_data_permissions (
    id SERIAL PRIMARY KEY,
    role_id INTEGER NOT NULL,
    resource VARCHAR(50) NOT NULL,
    data_scope INTEGER NOT NULL,
    dept_ids TEXT,
    create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    UNIQUE(role_id, resource)
);

-- 业务表示例：订单表
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    order_no VARCHAR(50) UNIQUE NOT NULL,
    customer_name VARCHAR(100) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    dept_id INTEGER NOT NULL,           -- 所属部门
    dept_path VARCHAR(500) NOT NULL,    -- 部门层级路径
    create_user_id INTEGER NOT NULL,    -- 创建用户
    create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (dept_id) REFERENCES departments(id),
    FOREIGN KEY (create_user_id) REFERENCES users(id)
);

-- 创建索引
CREATE INDEX idx_users_dept_id ON users(dept_id);
CREATE INDEX idx_users_dept_path ON users(dept_path);
CREATE INDEX idx_orders_dept_id ON orders(dept_id);
CREATE INDEX idx_orders_dept_path ON orders(dept_path);
CREATE INDEX idx_orders_create_user ON orders(create_user_id);
CREATE INDEX idx_orders_create_time ON orders(create_time);

-- 插入基础数据
-- 部门数据
INSERT INTO departments (id, name, parent_id, path, level) VALUES
(1, '总公司', 0, '/1', 1),
(2, '技术部', 1, '/1/2', 2),
(3, '销售部', 1, '/1/3', 2),
(4, '研发组', 2, '/1/2/4', 3),
(5, '测试组', 2, '/1/2/5', 3),
(6, '华北销售', 3, '/1/3/6', 3),
(7, '华南销售', 3, '/1/3/7', 3);

-- 角色数据
INSERT INTO roles (name, code, description) VALUES
('超级管理员', 'super_admin', '拥有所有权限'),
('部门经理', 'dept_manager', '部门管理权限'),
('普通员工', 'employee', '基础操作权限'),
('销售员', 'sales', '销售相关权限');

-- 权限数据
INSERT INTO permissions (name, code, resource, action, description) VALUES
('查看订单', 'order:read', 'order', 'read', '查看订单列表和详情'),
('创建订单', 'order:create', 'order', 'create', '创建新订单'),
('更新订单', 'order:update', 'order', 'update', '修改订单信息'),
('删除订单', 'order:delete', 'order', 'delete', '删除订单'),
('查看用户', 'user:read', 'user', 'read', '查看用户信息'),
('创建用户', 'user:create', 'user', 'create', '创建新用户'),
('更新用户', 'user:update', 'user', 'update', '修改用户信息'),
('删除用户', 'user:delete', 'user', 'delete', '删除用户');

-- 用户数据
INSERT INTO users (username, password_hash, email, dept_id, dept_path) VALUES
('admin', '$2a$10$hash', 'admin@company.com', 1, '/1'),
('tech_manager', '$2a$10$hash', 'tech@company.com', 2, '/1/2'),
('sales_manager', '$2a$10$hash', 'sales@company.com', 3, '/1/3'),
('developer', '$2a$10$hash', 'dev@company.com', 4, '/1/2/4'),
('tester', '$2a$10$hash', 'test@company.com', 5, '/1/2/5'),
('sales1', '$2a$10$hash', 'sales1@company.com', 6, '/1/3/6'),
('sales2', '$2a$10$hash', 'sales2@company.com', 7, '/1/3/7');

-- 用户角色关联
INSERT INTO user_roles (user_id, role_id) VALUES
(1, 1), -- admin -> super_admin
(2, 2), -- tech_manager -> dept_manager
(3, 2), -- sales_manager -> dept_manager  
(4, 3), -- developer -> employee
(5, 3), -- tester -> employee
(6, 4), -- sales1 -> sales
(7, 4); -- sales2 -> sales

-- 角色权限关联
INSERT INTO role_permissions (role_id, permission_id) VALUES
-- 超级管理员拥有所有权限
(1, 1), (1, 2), (1, 3), (1, 4), (1, 5), (1, 6), (1, 7), (1, 8),
-- 部门经理拥有查看、创建、更新权限
(2, 1), (2, 2), (2, 3), (2, 5), (2, 6), (2, 7),
-- 普通员工只有查看权限
(3, 1), (3, 5),
-- 销售员有订单相关权限
(4, 1), (4, 2), (4, 3);

-- 用户数据权限配置示例
INSERT INTO user_data_permissions (user_id, resource, data_scope) VALUES
(1, 'order', 1), -- admin 可以查看所有订单
(1, 'user', 1),  -- admin 可以查看所有用户
(2, 'order', 3), -- tech_manager 可以查看技术部及子部门订单
(2, 'user', 3),  -- tech_manager 可以查看技术部及子部门用户
(3, 'order', 3), -- sales_manager 可以查看销售部及子部门订单
(3, 'user', 3),  -- sales_manager 可以查看销售部及子部门用户
(4, 'order', 4), -- developer 只能查看自己创建的订单
(5, 'order', 4), -- tester 只能查看自己创建的订单
(6, 'order', 2), -- sales1 可以查看华北销售部订单
(7, 'order', 2); -- sales2 可以查看华南销售部订单

-- 示例订单数据
INSERT INTO orders (order_no, customer_name, amount, status, dept_id, dept_path, create_user_id) VALUES
('ORD001', '客户A', 1000.00, 'completed', 6, '/1/3/6', 6),
('ORD002', '客户B', 2000.00, 'pending', 7, '/1/3/7', 7),
('ORD003', '客户C', 1500.00, 'processing', 6, '/1/3/6', 6),
('ORD004', '客户D', 3000.00, 'completed', 4, '/1/2/4', 4),
('ORD005', '客户E', 2500.00, 'pending', 5, '/1/2/5', 5);