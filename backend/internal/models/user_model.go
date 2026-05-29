package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Email    string `json:"email" gorm:"unique;not null"`
	Name     string `json:"name" gorm:"not null"`
	Password string `json:"-" gorm:"not null"`
	IsAdmin  bool   `json:"is_admin"`
}

type UserRepository interface {
	CreateUser(user *User) error
	GetUserById(id uint) (*User, error)
	GetUserByEmail(email string) (*User, error)
}
