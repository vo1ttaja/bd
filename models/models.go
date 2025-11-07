package models

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type LoginForm struct {
	Email    string `form:"email" binding:"required,email"`
	Password string `form:"password" binding:"required"`
}

type Lecturer struct {
	LecturerID   int    `json:"lecturer_id" form:"lecturer_id"`
	LecturerName string `json:"lecturer_name" form:"name" binding:"required"`
	Birthday     string `json:"birthday" form:"birthday"`
	NumberPhone  string `json:"number_phone" form:"phone"`
	Email        string `json:"email" form:"email" binding:"required,email"`
	Password     string `json:"password" form:"password" binding:"required,min=6"`
	FacultyID    int    `json:"faculty_id" form:"faculty_id"`
}
