package services

import (
	"errors"
	"user-services/internal/db"
	"user-services/internal/models"

	"golang.org/x/crypto/bcrypt"
)

// RegisterUser inserts a new user into DB and returns userID
func RegisterUser(name, email, password string) (uint, error) {

	// check if email exists already
	var existing models.User
	if err := db.DB.Where("email = ?", email).First(&existing).Error; err == nil {
		return 0, errors.New("email already registered")
	}

	// hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, errors.New("failed to hash password")
	}

	// create user object
	user := models.User{
		Name:     name,
		Email:    email,
		Password: string(hashed),
	}

	// save to database
	if err := db.DB.Create(&user).Error; err != nil {
		return 0, err
	}

	return uint(user.ID), nil
}
