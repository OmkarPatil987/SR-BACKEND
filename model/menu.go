package model

import "time"

type Menu struct {
	ID           int        `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         string     `gorm:"column:uuid;NOT NULL" json:"uuid"`
	Name         string     `gorm:"column:name;not null" json:"name"`
	Slug         string     `gorm:"column:slug;not null;unique" json:"slug"`
	Icon         string     `gorm:"column:icon" json:"icon"`
	ParentID     int        `gorm:"column:parent_id;default:0" json:"parent_id"`
	URL          string     `gorm:"column:url" json:"url"`
	MenuOrder    int        `gorm:"column:menu_order;default:0" json:"menu_order"`
	IsNavigation int        `gorm:"column:is_navigation;default:1" json:"is_navigation"`
	UserType     string     `gorm:"column:user_type" json:"user_type"`
	CreatedBy    int        `gorm:"column:created_by" json:"created_by"`
	UpdatedBy    int        `gorm:"column:updated_by" json:"updated_by"`
	CreatedAt    time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt    *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
}

func (Menu) TableName() string {
	return "menus"
}
