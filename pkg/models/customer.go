package models

import "time"

type CustomerModel struct {
	ID        string     `gorm:"type:text;primaryKey"`
	UserID    string     `gorm:"type:text;index;not null"`
	Name      string     `gorm:"not null"`
	Email     string     
	Phone     string 		 `gorm:"not null"`
	Active    bool       `gorm:"default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time `gorm:"index"`
}


func (CustomerModel) TableName() string {
	return "customers"
}
