package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"web/models"

	"github.com/gin-gonic/gin"
)

// ShowStatementsPage отображает страницу ведомостей
func ShowStatementsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "statements.html", gin.H{
		"title": "Ведомости успеваемости",
	})
}

// ListStatements возвращает список ведомостей в формате JSON
func ListStatements(c *gin.Context) {
	var statements []models.Statement

	// Запрос с JOIN для получения ФИО студентов и названий предметов
	query := `
        SELECT 
            st.statement_id,
            st.student_id,
            s.student_name,
            COALESCE(st.exam_id, 0) as exam_id,
            COALESCE(e.exam_name, 'Не указан') as exam_name,
            COALESCE(st.mark, 0) as mark
        FROM statement st
        LEFT JOIN students s ON st.student_id = s.student_id
        LEFT JOIN exam e ON st.exam_id = e.exam_id
        ORDER BY s.student_name, e.exam_name`

	var rows *sql.Rows
	var err error

	// Пробуем выполнить запрос с JOIN
	rows, err = db.Query(query)
	if err != nil {
		log.Printf("Error querying statements with JOIN: %v", err)
		// Если запрос с JOIN не работает, пробуем упрощенный запрос
		query = `
            SELECT 
                statement_id,
                student_id,
                exam_id,
                mark
            FROM statement
            ORDER BY student_id`
		rows, err = db.Query(query)
		if err != nil {
			log.Printf("Error querying statements: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения ведомостей"})
			return
		}
		defer rows.Close()

		// Обрабатываем упрощенный запрос
		for rows.Next() {
			var st models.Statement
			var examID sql.NullInt64
			var mark sql.NullInt64

			err := rows.Scan(&st.StatementID, &st.StudentID, &examID, &mark)
			if err != nil {
				log.Printf("Error scanning statement row: %v", err)
				continue
			}

			if examID.Valid {
				st.ExamID = int(examID.Int64)
			}
			if mark.Valid {
				st.Mark = int(mark.Int64)
			}

			// Получаем имя студента отдельным запросом
			var studentName sql.NullString
			err = db.QueryRow("SELECT student_name FROM students WHERE student_id = $1", st.StudentID).Scan(&studentName)
			if err == nil && studentName.Valid {
				st.StudentName = studentName.String
			} else {
				st.StudentName = "Неизвестный студент"
			}

			// Получаем название предмета отдельным запросом
			if st.ExamID > 0 {
				var examName sql.NullString
				err = db.QueryRow("SELECT exam_name FROM exam WHERE exam_id = $1", st.ExamID).Scan(&examName)
				if err == nil && examName.Valid {
					st.ExamName = examName.String
				} else {
					st.ExamName = "Не указан"
				}
			} else {
				st.ExamName = "Не указан"
			}

			statements = append(statements, st)
		}
	} else {
		defer rows.Close()

		// Обрабатываем запрос с JOIN
		for rows.Next() {
			var st models.Statement
			var examID sql.NullInt64
			var mark sql.NullInt64
			var studentName sql.NullString
			var examName sql.NullString

			err := rows.Scan(&st.StatementID, &st.StudentID, &studentName, &examID, &examName, &mark)
			if err != nil {
				log.Printf("Error scanning statement row: %v", err)
				continue
			}

			if studentName.Valid {
				st.StudentName = studentName.String
			} else {
				st.StudentName = "Неизвестный студент"
			}

			if examID.Valid {
				st.ExamID = int(examID.Int64)
			}

			if examName.Valid {
				st.ExamName = examName.String
			} else {
				st.ExamName = "Не указан"
			}

			if mark.Valid {
				st.Mark = int(mark.Int64)
			}

			statements = append(statements, st)
		}
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error iterating statement rows: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обработки данных"})
		return
	}

	c.JSON(http.StatusOK, statements)
}

// StudentOption структура для выпадающего списка студентов
type StudentOption struct {
	StudentID   int    `json:"student_id"`
	StudentName string `json:"student_name"`
}

// ExamOption структура для выпадающего списка экзаменов
type ExamOption struct {
	ExamID   int    `json:"exam_id"`
	ExamName string `json:"exam_name"`
}

// GetStudentsList возвращает список студентов для выпадающего списка
func GetStudentsList(c *gin.Context) {
	var students []StudentOption

	query := `SELECT student_id, student_name FROM students ORDER BY student_name`
	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Error querying students: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения списка студентов"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var student StudentOption
		err := rows.Scan(&student.StudentID, &student.StudentName)
		if err != nil {
			log.Printf("Error scanning student row: %v", err)
			continue
		}
		students = append(students, student)
	}

	c.JSON(http.StatusOK, students)
}

// GetExamsList возвращает список экзаменов для выпадающего списка
func GetExamsList(c *gin.Context) {
	var exams []ExamOption

	query := `SELECT exam_id, exam_name FROM exam ORDER BY exam_name`
	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Error querying exams: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения списка экзаменов"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var exam ExamOption
		err := rows.Scan(&exam.ExamID, &exam.ExamName)
		if err != nil {
			log.Printf("Error scanning exam row: %v", err)
			continue
		}
		exams = append(exams, exam)
	}

	c.JSON(http.StatusOK, exams)
}

// getNextStatementID получает следующий доступный ID для ведомости
func getNextStatementID() int {
	var maxID sql.NullInt64
	err := db.QueryRow("SELECT MAX(statement_id) FROM statement").Scan(&maxID)
	if err != nil {
		log.Printf("Error getting max statement_id: %v", err)
		return 1
	}
	if !maxID.Valid {
		return 1
	}
	return int(maxID.Int64) + 1
}

// AddStatement добавляет новую ведомость (оценку)
func AddStatement(c *gin.Context) {
	var form models.StatementForm
	if err := c.ShouldBindJSON(&form); err != nil {
		log.Printf("Error binding statement form: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные данные"})
		return
	}

	// Валидация данных
	if form.StudentID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID студента обязателен"})
		return
	}
	if form.ExamID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID экзамена обязателен"})
		return
	}
	if form.Mark < 1 || form.Mark > 5 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Оценка должна быть от 1 до 5"})
		return
	}

	log.Printf("Adding statement: student_id=%d, exam_id=%d, mark=%d", form.StudentID, form.ExamID, form.Mark)

	// Получаем следующий ID для ведомости
	statementID := getNextStatementID()

	// Вставляем новую ведомость
	_, err := db.Exec(`
        INSERT INTO statement (statement_id, student_id, exam_id, mark) 
        VALUES ($1, $2, $3, $4)`,
		statementID, form.StudentID, form.ExamID, form.Mark)

	if err != nil {
		log.Printf("Error adding statement: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка добавления ведомости: " + err.Error()})
		return
	}

	log.Printf("Statement added successfully with ID: %d", statementID)

	c.JSON(http.StatusOK, gin.H{
		"message":     "Оценка успешно добавлена",
		"statement_id": statementID,
	})
}

// UpdateStatement обновляет существующую ведомость (оценку)
func UpdateStatement(c *gin.Context) {
	statementIDStr := c.Param("id")
	statementID, err := strconv.Atoi(statementIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID ведомости"})
		return
	}

	var form models.StatementForm
	if err := c.ShouldBindJSON(&form); err != nil {
		log.Printf("Error binding statement form: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные данные"})
		return
	}

	// Валидация данных
	if form.StudentID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID студента обязателен"})
		return
	}
	if form.ExamID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID экзамена обязателен"})
		return
	}
	if form.Mark < 1 || form.Mark > 5 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Оценка должна быть от 1 до 5"})
		return
	}

	log.Printf("Updating statement ID %d: student_id=%d, exam_id=%d, mark=%d",
		statementID, form.StudentID, form.ExamID, form.Mark)

	// Обновляем ведомость
	result, err := db.Exec(`
        UPDATE statement 
        SET student_id = $1, exam_id = $2, mark = $3
        WHERE statement_id = $4`,
		form.StudentID, form.ExamID, form.Mark, statementID)

	if err != nil {
		log.Printf("Error updating statement: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обновления ведомости: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ведомость не найдена"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Оценка успешно обновлена"})
}

// DeleteStatement удаляет ведомость (оценку)
func DeleteStatement(c *gin.Context) {
	statementIDStr := c.Param("id")
	statementID, err := strconv.Atoi(statementIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID ведомости"})
		return
	}

	log.Printf("Deleting statement ID: %d", statementID)

	result, err := db.Exec("DELETE FROM statement WHERE statement_id = $1", statementID)
	if err != nil {
		log.Printf("Error deleting statement: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка удаления ведомости"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ведомость не найдена"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Оценка успешно удалена"})
}

// GetStudentRatings возвращает рейтинг студентов с их средним баллом
func GetStudentRatings(c *gin.Context) {
	var ratings []models.StudentRating

	// Запрос для вычисления среднего балла по каждому студенту
	query := `
        SELECT 
            s.student_id,
            s.student_name,
            COALESCE(ROUND(AVG(st.mark)::numeric, 2), 0) as average_mark,
            COUNT(st.mark) as total_marks
        FROM students s
        LEFT JOIN statement st ON s.student_id = st.student_id
        GROUP BY s.student_id, s.student_name
        ORDER BY average_mark DESC, s.student_name`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Error querying student ratings: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения рейтинга студентов"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var rating models.StudentRating
		var averageMark sql.NullFloat64
		var totalMarks sql.NullInt64

		err := rows.Scan(&rating.StudentID, &rating.StudentName, &averageMark, &totalMarks)
		if err != nil {
			log.Printf("Error scanning rating row: %v", err)
			continue
		}

		if averageMark.Valid {
			rating.AverageMark = averageMark.Float64
		} else {
			rating.AverageMark = 0
		}

		if totalMarks.Valid {
			rating.TotalMarks = int(totalMarks.Int64)
		} else {
			rating.TotalMarks = 0
		}

		ratings = append(ratings, rating)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error iterating rating rows: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обработки данных"})
		return
	}

	c.JSON(http.StatusOK, ratings)
}

