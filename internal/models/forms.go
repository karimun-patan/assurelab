package models

import "ukiran.com/assurelab/internal/validator"

// UserRegisterForm carries the values posted by the registration page so they
// can be rendered back to the user when validation fails.
type UserRegisterForm struct {
	Name                string `form:"name"`
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}
