package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
	"web/models"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var db *sql.DB

// SetDB устанавливаем подключение к базе данных для handlers
func SetDB(database *sql.DB) {
	db = database
}

// ShowLoginPage Обработчики аутентификации
func ShowLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Авторизация",
	})
}

func checkPassword(inputCode, storedCode string) bool {
	return inputCode == storedCode
}

func HandleLogin(c *gin.Context) {
	var form models.LoginForm
	if err := c.ShouldBind(&form); err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"error": "Пожалуйста, проверьте правильность введенных данных",
		})
		return
	}

	// Поиск преподавателя по email
	var lecturer models.Lecturer
	var storedPassword string

	err := db.QueryRow(`
		SELECT lecturer_id, lecturer_name, birthday, number_phone, email, faculty_id, password 
		FROM lecturers WHERE email = $1`, form.Email).
		Scan(&lecturer.LecturerID, &lecturer.LecturerName, &lecturer.Birthday, &lecturer.NumberPhone, &lecturer.Email, &lecturer.FacultyID, &storedPassword)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.HTML(http.StatusUnauthorized, "login.html", gin.H{
				"error": "Пользователь с таким email не найден",
			})
			return
		}
		log.Printf("Database error: %v", err)
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{
			"error": "Ошибка сервера при поиске пользователя",
		})
		return
	}

	// Проверка пароля
	if !checkPassword(form.Password, storedPassword) {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error": "Неверный пароль",
		})
		return
	}

	// Успешная авторизация - устанавливаем сессию
	c.SetCookie("lecturer_id", fmt.Sprintf("%d", lecturer.LecturerID), 3600, "/", "", false, true)
	c.SetCookie("lecturer_name", lecturer.LecturerName, 3600, "/", "", false, true)
	c.SetCookie("lecturer_email", lecturer.Email, 3600, "/", "", false, true)

	c.Redirect(http.StatusFound, "/dashboard")
}

func ShowRegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{
		"title": "Регистрация",
	})
}

func HandleRegister(c *gin.Context) {
	var lecturer models.Lecturer
	if err := c.ShouldBind(&lecturer); err != nil {

		// Детализация ошибок валидации
		var errorMessage string
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			for _, fieldError := range validationErrors {
				switch fieldError.Field() {
				case "LecturerName":
					errorMessage = "ФИО преподавателя обязательно для заполнения"
				case "Email":
					if fieldError.Tag() == "required" {
						errorMessage = "Email обязателен для заполнения"
					} else {
						errorMessage = "Введите корректный email адрес"
					}
				case "Password":
					if fieldError.Tag() == "required" {
						errorMessage = "Пароль обязателен для заполнения"
					} else {
						errorMessage = "Пароль должен содержать минимум 6 символов"
					}
				}
			}
		}

		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": errorMessage,
			// Можно также вернуть введенные данные для повторного заполнения
			"formData": lecturer,
		})
		return
	}

	// Проверка, что email не занят
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM lecturers WHERE email = $1", lecturer.Email).Scan(&count)
	if err != nil {
		log.Printf("Email check error: %v", err)
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Ошибка проверки email",
		})
		return
	}

	if count > 0 {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Пользователь с таким email уже существует",
		})
		return
	}

	// Преобразование даты для PostgreSQL
	var birthdaySQL interface{}
	if lecturer.Birthday != "" {
		birthdaySQL = lecturer.Birthday
	} else {
		birthdaySQL = nil
	}

	// Вставка в базу данных (используем RETURNING для получения ID)
	var lecturerID = getNextLecturerID()
	_, err = db.Exec(`
		INSERT INTO lecturers (lecturer_id, lecturer_name, birthday, number_phone, email, password, faculty_id) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		lecturerID, lecturer.LecturerName, birthdaySQL, lecturer.NumberPhone, lecturer.Email, lecturer.Password, lecturer.FacultyID)

	if err != nil {
		log.Printf("Registration error: %v", err)
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Ошибка при регистрации: " + err.Error(),
		})
		return
	}

	// Устанавливаем куки и перенаправляем на dashboard
	c.SetCookie("lecturer_id", fmt.Sprintf("%d", lecturerID), 3600, "/", "", false, true)
	c.SetCookie("lecturer_name", lecturer.LecturerName, 3600, "/", "", false, true)
	c.SetCookie("lecturer_email", lecturer.Email, 3600, "/", "", false, true)

	c.Redirect(http.StatusFound, "/dashboard")
}

func getNextLecturerID() int {
	var maxID sql.NullInt64
	err := db.QueryRow("SELECT MAX(lecturer_id) FROM lecturers").Scan(&maxID)
	if err != nil {
		log.Printf("Error getting max lecturer_id: %v", err)
		return 1
	}
	if !maxID.Valid {
		// Таблица пуста, возвращаем первый ID
		return 1
	}
	return int(maxID.Int64) + 1
}

func ShowDashboard(c *gin.Context) {
	lecturerID, err := c.Cookie("lecturer_id")
	if err != nil || lecturerID == "" {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	lecturerName, _ := c.Cookie("lecturer_name")

	c.HTML(http.StatusOK, "base.html", gin.H{
		"title":        "Главная страница",
		"lecturerName": lecturerName,
		"currentYear":  time.Now().Year(),
	})
}

func HandleLogout(c *gin.Context) {
	c.SetCookie("lecturer_id", "", -1, "/", "", false, true)
	c.SetCookie("lecturer_name", "", -1, "/", "", false, true)
	c.SetCookie("lecturer_email", "", -1, "/", "", false, true)

	c.Redirect(http.StatusFound, "/login")
}

// AuthMiddleware проверяет авторизацию пользователя
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		lecturerID, err := c.Cookie("lecturer_id")
		if err != nil || lecturerID == "" {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		c.Next()
	}
}
