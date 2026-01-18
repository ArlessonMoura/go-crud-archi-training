package models

import "time"

type CustomerModel struct {
	ID        string     `gorm:"type:uuid;primaryKey"`
	Name      string     `gorm:"not null"`
	Email     string     `gorm:"uniqueIndex;not null"`
	Phone     string
	Active    bool       `gorm:"default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time `gorm:"index"`
}

func (CustomerModel) TableName() string {
	return "customers"
}
