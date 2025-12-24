package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"web/models"

	"github.com/gin-gonic/gin"
)

// ShowExamsPage отображает страницу управления экзаменами
func ShowExamsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "exams.html", gin.H{
		"title": "Управление экзаменами",
	})
}

// ListExams возвращает список экзаменов в формате JSON
func ListExams(c *gin.Context) {
	lecturerID, err := c.Cookie("lecturer_id")
	if err != nil || lecturerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
		return
	}

	lecturerIDInt, err := strconv.Atoi(lecturerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID преподавателя"})
		return
	}

	var exams []models.Exam
	query := `
        SELECT e.exam_id, e.exam_name, e.exam_date, e.lecturer_id, l.lecturer_name 
        FROM exam e 
        LEFT JOIN lecturers l ON e.lecturer_id = l.lecturer_id 
        WHERE e.lecturer_id = $1 
        ORDER BY e.exam_date`

	rows, err := db.Query(query, lecturerIDInt)
	if err != nil {
		log.Printf("Error querying exams: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения данных"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var exam models.Exam
		err := rows.Scan(&exam.ExamID, &exam.ExamName, &exam.ExamDate, &exam.LecturerID, &exam.LecturerName)
		if err != nil {
			log.Printf("Error scanning exam row: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка чтения данных"})
			return
		}
		exams = append(exams, exam)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error iterating exam rows: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обработки данных"})
		return
	}

	c.JSON(http.StatusOK, exams)
}

// getNextExamID получает следующий доступный ID для экзамена
func getNextExamID() int {
	var maxID sql.NullInt64
	err := db.QueryRow("SELECT MAX(exam_id) FROM exam").Scan(&maxID)
	if err != nil {
		log.Printf("Error getting max exam_id: %v", err)
		return 1
	}
	if !maxID.Valid {
		// Таблица пуста, возвращаем первый ID
		return 1
	}
	return int(maxID.Int64) + 1
}

// AddExam добавляет новый экзамен
func AddExam(c *gin.Context) {
	lecturerID, err := c.Cookie("lecturer_id")
	if err != nil || lecturerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
		return
	}

	var form models.ExamForm
	if err := c.ShouldBindJSON(&form); err != nil {
		log.Printf("Error binding exam form: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные данные: " + err.Error()})
		return
	}

	// Валидация данных
	if form.ExamName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Название экзамена обязательно"})
		return
	}
	if form.ExamDate == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Дата экзамена обязательна"})
		return
	}

	lecturerIDInt, err := strconv.Atoi(lecturerID)
	if err != nil {
		log.Printf("Error converting lecturer_id to int: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID преподавателя"})
		return
	}

	log.Printf("Adding exam: name=%s, date=%s, lecturer_id=%d", form.ExamName, form.ExamDate, lecturerIDInt)

	// Получаем следующий ID для экзамена
	examID := getNextExamID()

	_, err = db.Exec(`
        INSERT INTO exam (exam_id, exam_name, exam_date, lecturer_id) 
        VALUES ($1, $2, $3, $4)`,
		examID, form.ExamName, form.ExamDate, lecturerIDInt)

	if err != nil {
		log.Printf("Error adding exam to database: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка добавления экзамена: " + err.Error()})
		return
	}

	log.Printf("Exam added successfully with ID: %d", examID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Экзамен успешно добавлен",
		"exam_id": examID,
	})
}

// UpdateExam обновляет существующий экзамен
func UpdateExam(c *gin.Context) {
	examIDStr := c.Param("id")
	examID, err := strconv.Atoi(examIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID экзамена"})
		return
	}

	lecturerID, err := c.Cookie("lecturer_id")
	if err != nil || lecturerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
		return
	}

	lecturerIDInt, err := strconv.Atoi(lecturerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID преподавателя"})
		return
	}

	var form models.ExamForm
	if err := c.ShouldBindJSON(&form); err != nil {
		log.Printf("Error binding exam form: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные данные"})
		return
	}

	result, err := db.Exec(`
        UPDATE exam 
        SET exam_name = $1, exam_date = $2 
        WHERE exam_id = $3 AND lecturer_id = $4`,
		form.ExamName, form.ExamDate, examID, lecturerIDInt)

	if err != nil {
		log.Printf("Error updating exam: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обновления экзамена"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Экзамен не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Экзамен успешно обновлен"})
}

// DeleteExam удаляет экзамен
func DeleteExam(c *gin.Context) {
	examIDStr := c.Param("id")
	examID, err := strconv.Atoi(examIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID экзамена"})
		return
	}

	lecturerID, err := c.Cookie("lecturer_id")
	if err != nil || lecturerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
		return
	}

	lecturerIDInt, err := strconv.Atoi(lecturerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID преподавателя"})
		return
	}

	result, err := db.Exec(`
        DELETE FROM exam 
        WHERE exam_id = $1 AND lecturer_id = $2`,
		examID, lecturerIDInt)

	if err != nil {
		log.Printf("Error deleting exam: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка удаления экзамена"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Экзамен не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Экзамен успешно удален"})
}
