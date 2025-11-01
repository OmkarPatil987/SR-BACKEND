package model

import "time"

type Permission struct {
	ID             int        `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID           string     `gorm:"column:uuid;NOT NULL" json:"uuid"`
	MenuID         int        `gorm:"column:menu_id;not null" json:"menu_id"`
	PermissionName string     `gorm:"column:permission_name;not null" json:"permission_name"`
	Slug           string     `gorm:"column:slug;not null" json:"slug"`
	CreatedBy      int        `gorm:"column:created_by" json:"created_by"`
	CreatedAt      time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
}

func (Permission) TableName() string {
	return "permissions"
}

type RolePermission struct {
	ID           int        `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleID       int        `gorm:"column:role_id;not null" json:"role_id"`
	MenuID       int        `gorm:"column:menu_id;not null" json:"menu_id"`
	PermissionID int        `gorm:"column:permission_id;not null" json:"permission_id"`
	CreatedBy    int        `gorm:"column:created_by" json:"created_by"`
	CreatedAt    time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt    *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
}

func (RolePermission) TableName() string {
	return "role_permissions"
}
