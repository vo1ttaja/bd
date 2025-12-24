package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"web/models"

	"github.com/gin-gonic/gin"
)

// ShowStudentsPage отображает страницу управления студентами
func ShowStudentsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "students.html", gin.H{
		"title": "Управление студентами",
	})
}

// ListStudents возвращает список студентов в формате JSON
func ListStudents(c *gin.Context) {
	searchQuery := c.Query("search")
	sortBy := c.Query("sort") // "group" или "kurs"

	var students []models.Student
	var query string
	var args []interface{}

	// Запрос с использованием правильных названий колонок из схемы БД
	// student_id, student_name, birthday (date), number_phone (varchar), email (varchar), kurs (integer), group_id (integer)
	baseQuery := `
        SELECT s.student_id, 
               s.student_name, 
               COALESCE(s.group_id, 0) as group_id,
               COALESCE(s.kurs, 0) as kurs,
               s.birthday::text,
               s.email,
               s.number_phone
        FROM students s 
        WHERE 1=1`

	// Поиск по ФИО
	if searchQuery != "" {
		baseQuery += " AND s.student_name ILIKE $1"
		args = append(args, "%"+searchQuery+"%")
	}

	// Сортировка
	switch sortBy {
	case "group":
		baseQuery += " ORDER BY COALESCE(s.group_id, 0), s.student_name"
	case "kurs":
		baseQuery += " ORDER BY COALESCE(s.group_id, 0), s.student_name"
	default:
		baseQuery += " ORDER BY s.student_name"
	}

	query = baseQuery

	var rows *sql.Rows
	var err error
	if len(args) > 0 {
		rows, err = db.Query(query, args...)
	} else {
		rows, err = db.Query(query)
	}
	if err != nil {
		log.Printf("Error querying students (with subqueries): %v", err)
		// Пробуем простой запрос без подзапросов
		baseQuerySimple := `
            SELECT s.student_id, 
                   s.student_name, 
                   COALESCE(s.group_id, 0) as group_id
            FROM students s 
            WHERE 1=1`
		
		if searchQuery != "" {
			baseQuerySimple += " AND s.student_name ILIKE $1"
		}
		switch sortBy {
		case "group":
			baseQuerySimple += " ORDER BY COALESCE(s.group_id, 0), s.student_name"
		case "kurs":
			baseQuerySimple += " ORDER BY COALESCE(s.group_id, 0), s.student_name"
		default:
			baseQuerySimple += " ORDER BY s.student_name"
		}
		
		if len(args) > 0 {
			rows, err = db.Query(baseQuerySimple, args...)
		} else {
			rows, err = db.Query(baseQuerySimple)
		}
		
		if err != nil {
			log.Printf("Error querying students (simple): %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения данных: " + err.Error()})
			return
		}
		defer rows.Close()
		// Используем простой scan без опциональных полей
		for rows.Next() {
			var student models.Student
			var groupID int
			scanErr := rows.Scan(&student.StudentID, &student.StudentName, &groupID)
			if scanErr != nil {
				log.Printf("Error scanning student row: %v", scanErr)
				continue
			}
			student.GroupID = groupID
			students = append(students, student)
		}
		if err = rows.Err(); err != nil {
			log.Printf("Error iterating student rows: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обработки данных"})
			return
		}
		c.JSON(http.StatusOK, students)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var student models.Student
		var groupID int
		var kurs sql.NullInt64
		var birthday, email, numberPhone sql.NullString

		scanErr := rows.Scan(&student.StudentID, &student.StudentName, &groupID,
			&kurs, &birthday, &email, &numberPhone)

		if scanErr != nil {
			log.Printf("Error scanning student row: %v", scanErr)
			// Если ошибка из-за отсутствия колонок в подзапросах, пробуем без них
			// Но это не должно происходить, так как подзапросы возвращают NULL если колонки нет
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка чтения данных: " + scanErr.Error()})
			return
		}

		student.GroupID = groupID

		if kurs.Valid {
			student.Kurs = int(kurs.Int64)
		}
		if birthday.Valid && birthday.String != "" {
			student.Birthday = birthday.String
		}
		if email.Valid && email.String != "" {
			student.Email = email.String
		}
		if numberPhone.Valid && numberPhone.String != "" {
			student.NumberPhone = numberPhone.String
		}

		students = append(students, student)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error iterating student rows: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обработки данных"})
		return
	}

	c.JSON(http.StatusOK, students)
}

// getNextStudentID получает следующий доступный ID для студента
func getNextStudentID() int {
	var maxID sql.NullInt64
	err := db.QueryRow("SELECT MAX(student_id) FROM students").Scan(&maxID)
	if err != nil {
		log.Printf("Error getting max student_id: %v", err)
		return 1
	}
	if !maxID.Valid {
		// Таблица пуста, возвращаем первый ID
		return 1
	}
	return int(maxID.Int64) + 1
}

// AddStudent добавляет нового студента
func AddStudent(c *gin.Context) {
	var form models.StudentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		log.Printf("Error binding student form: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные данные: " + err.Error()})
		return
	}

	// Валидация данных
	if form.StudentName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ФИО студента обязательно"})
		return
	}

	log.Printf("Adding student: name=%s, group_id=%d, kurs=%d", form.StudentName, form.GroupID, form.Kurs)

	// Получаем следующий ID для студента
	studentID := getNextStudentID()

	// Преобразование даты для PostgreSQL
	var birthdaySQL interface{}
	if form.Birthday != "" {
		birthdaySQL = form.Birthday
	} else {
		birthdaySQL = nil
	}

	var emailSQL interface{}
	if form.Email != "" {
		emailSQL = form.Email
	} else {
		emailSQL = nil
	}

	var phoneSQL interface{}
	if form.NumberPhone != "" {
		phoneSQL = form.NumberPhone
	} else {
		phoneSQL = nil
	}

	// Вставляем с правильными названиями колонок
	_, err := db.Exec(`
        INSERT INTO students (student_id, student_name, group_id, kurs, birthday, email, number_phone) 
        VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		studentID, form.StudentName, form.GroupID, form.Kurs, birthdaySQL, emailSQL, phoneSQL)

	if err != nil {
		// Если ошибка, пробуем без опциональных полей
		log.Printf("Error adding student: %v", err)
		_, err = db.Exec(`
            INSERT INTO students (student_id, student_name, group_id, birthday, email, number_phone) 
            VALUES ($1, $2, $3, $4, $5, $6)`,
			studentID, form.StudentName, form.GroupID, birthdaySQL, emailSQL, phoneSQL)
		if err != nil {
			log.Printf("Error adding student to database: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка добавления студента: " + err.Error()})
			return
		}
	}

	log.Printf("Student added successfully with ID: %d", studentID)

	c.JSON(http.StatusOK, gin.H{
		"message":    "Студент успешно добавлен",
		"student_id": studentID,
	})
}

// UpdateStudent обновляет существующего студента
func UpdateStudent(c *gin.Context) {
	studentIDStr := c.Param("id")
	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID студента"})
		return
	}

	var form models.StudentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		log.Printf("Error binding student form: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные данные"})
		return
	}

	log.Printf("Updating student ID %d: name=%s, group_id=%d, kurs=%d, birthday=%s, email=%s, number_phone=%s",
		studentID, form.StudentName, form.GroupID, form.Kurs, form.Birthday, form.Email, form.NumberPhone)

	// Валидация данных
	if form.StudentName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ФИО студента обязательно"})
		return
	}

	// Преобразование даты для PostgreSQL
	var birthdaySQL interface{}
	if form.Birthday != "" {
		birthdaySQL = form.Birthday
	} else {
		birthdaySQL = nil
	}

	var emailSQL interface{}
	if form.Email != "" {
		emailSQL = form.Email
	} else {
		emailSQL = nil
	}

	var phoneSQL interface{}
	if form.NumberPhone != "" {
		phoneSQL = form.NumberPhone
	} else {
		phoneSQL = nil
	}

	// Обновляем с правильными названиями колонок
	// Сначала пробуем обновить все поля, включая kurs
	var result sql.Result
	
	result, err = db.Exec(`
        UPDATE students 
        SET student_name = $1, group_id = $2, kurs = $3, birthday = $4, email = $5, number_phone = $6
        WHERE student_id = $7`,
		form.StudentName, form.GroupID, form.Kurs, birthdaySQL, emailSQL, phoneSQL, studentID)

	if err != nil {
		// Если ошибка из-за отсутствия колонки kurs, пробуем без неё
		log.Printf("Error updating student with kurs: %v", err)
		result, err = db.Exec(`
            UPDATE students 
            SET student_name = $1, group_id = $2, birthday = $3, email = $4, number_phone = $5
            WHERE student_id = $6`,
			form.StudentName, form.GroupID, birthdaySQL, emailSQL, phoneSQL, studentID)
		if err != nil {
			log.Printf("Error updating student: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обновления студента: " + err.Error()})
			return
		}
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Студент не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Студент успешно обновлен"})
}

// DeleteStudent удаляет студента
func DeleteStudent(c *gin.Context) {
	studentIDStr := c.Param("id")
	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID студента"})
		return
	}

	result, err := db.Exec(`
        DELETE FROM students 
        WHERE student_id = $1`,
		studentID)

	if err != nil {
		log.Printf("Error deleting student: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка удаления студента"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Студент не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Студент успешно удален"})
}
