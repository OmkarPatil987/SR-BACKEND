package model

import "time"

type User struct {
	ID                int        `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID              string     `gorm:"column:uuid;NOT NULL" json:"uuid"`
	Name              string     `gorm:"column:name;not null" json:"name"`
	Email             string     `gorm:"column:email;not null;unique" json:"email"`
	Mobile            string     `gorm:"column:mobile;not null" json:"mobile"`
	Password          string     `gorm:"column:password;not null" json:"-"`
	UserType          int        `gorm:"column:user_type;not null" json:"user_type"`
	IsActive          bool       `gorm:"column:is_active;default:true" json:"is_active"`
	IsPasswordChanged bool       `gorm:"column:is_password_changed;default:false" json:"is_password_changed"`
	CreatedBy         int        `gorm:"column:created_by" json:"created_by"`
	UpdatedBy         int        `gorm:"column:updated_by" json:"updated_by"`
	CreatedAt         time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt         *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
}

func (User) TableName() string {
	return "users"
}

type UserTypeMaster struct {
	ID        int        `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID      string     `gorm:"column:uuid;NOT NULL" json:"uuid"`
	UserType  string     `gorm:"column:user_type;not null;unique" json:"user_type"`
	Label     string     `gorm:"column:label;not null" json:"label"`
	CreatedAt time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
}

func (UserTypeMaster) TableName() string {
	return "user_type_master"
}
