package models

import "gorm.io/gorm"

type Notification struct {
	gorm.Model // adds ID, CreatedAt, UpdatedAt, DeletedAt
	UserID     int
	Title      string
	Message    string
}
