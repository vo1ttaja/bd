package handlers

type Exam struct {
	ExamID       int    `json:"exam_id" db:"exam_id"`
	ExamName     string `json:"exam_name" db:"exam_name" binding:"required"`
	ExamDate     string `json:"exam_date" db:"exam_date" binding:"required"`
	LecturerID   int    `json:"lecturer_id" db:"lecturer_id"`
	LecturerName string `json:"lecturer_name,omitempty"`
}
