package models

import "gorm.io/gorm"

type Notification struct {
	gorm.Model // adds ID, CreatedAt, UpdatedAt, DeletedAt
	UserID     int
	Title      string
	Message    string
}
type UserRegisteredEvent struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
