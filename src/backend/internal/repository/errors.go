// Package repository 提供数据访问层。MVP使用内存实现，生产环境替换为PostgreSQL。
// 多租户隔离：所有查询强制带 user_id 条件（硬规则#12）。
package repository

import "errors"

// ErrNotFound 记录不存在（对应 HTTP 404）
var ErrNotFound = errors.New("record not found")

// ErrDuplicate 记录已存在（对应 HTTP 409，手机号重复注册等）
var ErrDuplicate = errors.New("record already exists")
