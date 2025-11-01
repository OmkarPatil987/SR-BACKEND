package model

import "time"

type Role struct {
	ID        int        `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID      string     `gorm:"column:uuid;NOT NULL" json:"uuid"`
	Name      string     `gorm:"column:name;not null" json:"name"`
	Slug      string     `gorm:"column:slug;not null;unique" json:"slug"`
	UserType  int        `gorm:"column:user_type;not null" json:"user_type"`
	CreatedBy int        `gorm:"column:created_by" json:"created_by"`
	UpdatedBy int        `gorm:"column:updated_by" json:"updated_by"`
	CreatedAt time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
}

func (Role) TableName() string {
	return "roles"
}

type UserRole struct {
	ID        int       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int       `gorm:"column:user_id;not null" json:"user_id"`
	RoleID    int       `gorm:"column:role_id;not null" json:"role_id"`
	CreatedBy int       `gorm:"column:created_by" json:"created_by"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (UserRole) TableName() string {
	return "user_roles"
}
