package models

import "time"

type UserRole string

const (
	UserRoleUser  UserRole = "USER"
	UserRoleAdmin UserRole = "ADMIN"
)

type UserModel struct {
	ID        string     `gorm:"type:text;primaryKey"`
	Name      string     `gorm:"not null"`
	Email     string     `gorm:"uniqueIndex;not null"`
	Password  string     `gorm:"not null"`
	Role      UserRole   `gorm:"type:text;not null;default:'USER'"`
	Active    bool       `gorm:"default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time `gorm:"index"`
}

func (UserModel) TableName() string {
	return "users"
}
