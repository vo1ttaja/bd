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

type ExamForm struct {
	ExamName   string `json:"exam_name" form:"exam_name" binding:"required"`
	ExamDate   string `json:"exam_date" form:"exam_date" binding:"required"`
	LecturerID int    `json:"lecturer_id" form:"lecturer_id"`
}

type Exam struct {
	ExamID       int    `json:"exam_id" db:"exam_id"`
	ExamName     string `json:"exam_name" db:"exam_name" binding:"required"`
	ExamDate     string `json:"exam_date" db:"exam_date" binding:"required"`
	LecturerID   int    `json:"lecturer_id" db:"lecturer_id"`
	LecturerName string `json:"lecturer_name,omitempty" db:"lecturer_name"`
}

type StudentForm struct {
	StudentName string `json:"student_name" form:"student_name" binding:"required"`
	GroupID     int    `json:"group_id" form:"group_id"`
	Kurs        int    `json:"kurs" form:"kurs"`
	Birthday    string `json:"birthday" form:"birthday"`
	Email       string `json:"email" form:"email"`
	NumberPhone string `json:"number_phone" form:"number_phone"`
}

type Student struct {
	StudentID   int    `json:"student_id" db:"student_id"`
	StudentName string `json:"student_name" db:"student_name"`
	GroupID     int    `json:"group_id" db:"group_id"`
	GroupName   string `json:"group_name,omitempty" db:"group_name"`
	Kurs        int    `json:"kurs" db:"kurs"`
	Birthday    string `json:"birthday,omitempty" db:"birthday"`
	Email       string `json:"email,omitempty" db:"email"`
	NumberPhone string `json:"number_phone,omitempty" db:"number_phone"`
}

type StatementForm struct {
	StudentID int `json:"student_id" form:"student_id" binding:"required"`
	ExamID    int `json:"exam_id" form:"exam_id" binding:"required"`
	Mark      int `json:"mark" form:"mark" binding:"required"`
}

type Statement struct {
	StatementID int    `json:"statement_id" db:"statement_id"`
	StudentID   int    `json:"student_id" db:"student_id"`
	StudentName string `json:"student_name" db:"student_name"`
	ExamID      int    `json:"exam_id,omitempty" db:"exam_id"`
	ExamName    string `json:"exam_name" db:"exam_name"`
	Mark        int    `json:"mark" db:"mark"`
}

type StudentRating struct {
	StudentID   int     `json:"student_id" db:"student_id"`
	StudentName string  `json:"student_name" db:"student_name"`
	AverageMark float64 `json:"average_mark" db:"average_mark"`
	TotalMarks  int     `json:"total_marks" db:"total_marks"`
}
