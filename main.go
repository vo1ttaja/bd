package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	_ "github.com/lib/pq"
)

var db *sql.DB

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type Lecturer struct {
	LecturerId   int
	LecturerName string `form:"name" binding:"required"`
	Birthday     string `form:"birthday"`
	NumberPhone  string `form:"phone"`
	Email        string `form:"email" binding:"required,email"`
	Password     string `form:"password" binding:"required,min=6"`
	FacultyId    int    `form:"faculty_id"`
}

type LoginForm struct {
	Email    string `form:"email" binding:"required,email"`
	Password string `form:"password" binding:"required"`
}

// создаём конфигурацию для подключения БД
func loadConfig() Config {
	return Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "12345678"),
		DBName:   getEnv("DB_NAME", "my_db"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}
}

// проверка переменной окружения, если нет - значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// инициализация подключения к БД
func initDB() {
	config := loadConfig()

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error connecting to database:", err)
	}

	// Проверяем соединение
	err = db.Ping()
	if err != nil {
		log.Fatal("Error pinging database:", err)
	}

	// Проверяем существование таблицы lecturers
	checkTableSQL := `
	SELECT EXISTS (
		SELECT FROM information_schema.tables 
		WHERE table_schema = 'public' 
		AND table_name = 'lecturers'
	);
	`

	var tableExists bool
	err = db.QueryRow(checkTableSQL).Scan(&tableExists)
	if err != nil {
		log.Fatal("Error checking table existence:", err)
	}

	if !tableExists {
		log.Fatal("Table 'lecturers' does not exist in the database")
	}

	fmt.Println("Successfully connected to PostgreSQL database")
}

/*func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}*/

func checkPassword(inputCode, storedCode string) bool {
	return inputCode == storedCode
}

func main() {
	initDB()
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {

		}
	}(db)

	router := gin.Default()

	// Загрузка шаблонов
	router.LoadHTMLGlob("templates/*")

	// Статические файлы
	router.Static("/static", "./static")

	// Маршруты
	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/login")
	})

	router.GET("/login", showLoginPage)
	router.POST("/login", handleLogin)
	router.GET("/register", showRegisterPage)
	router.POST("/register", handleRegister)
	router.GET("/dashboard", showDashboard)
	router.GET("/logout", handleLogout)

	// Запуск сервера
	port := getEnv("PORT", "8080")
	fmt.Printf("Server started on http://localhost:%s\n", port)
	router.Run(":" + port)
}

func showLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Авторизация",
	})
}

func showRegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{
		"title": "Регистрация",
	})
}

func handleLogin(c *gin.Context) {
	var form LoginForm
	if err := c.ShouldBind(&form); err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"error": "Пожалуйста, проверьте правильность введенных данных",
		})
		return
	}

	// Поиск преподавателя по email
	var lecturer Lecturer
	var storedPassword string

	err := db.QueryRow(`
		SELECT lecturer_id, lecturer_name, birthday, number_phone, email, faculty_id, password 
		FROM lecturers WHERE email = $1`, form.Email).
		Scan(&lecturer.LecturerId, &lecturer.LecturerName, &lecturer.Birthday, &lecturer.NumberPhone, &lecturer.Email, &lecturer.FacultyId, &storedPassword)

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
	c.SetCookie("lecturer_id", fmt.Sprintf("%d", lecturer.LecturerId), 3600, "/", "", false, true)
	c.SetCookie("lecturer_name", lecturer.LecturerName, 3600, "/", "", false, true)
	c.SetCookie("lecturer_email", lecturer.Email, 3600, "/", "", false, true)

	c.Redirect(http.StatusFound, "/dashboard")
}

func handleRegister(c *gin.Context) {
	var lecturer Lecturer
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
	/*if err := c.ShouldBind(&lecturer); err != nil {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Пожалуйста, заполните все обязательные поля правильно",
		})
		return
	}*/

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

	// Хеширование пароля
	/*hashedPassword, err := hashPassword(lecturer.password)
	if err != nil {
		log.Printf("Password hash error: %v", err)
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Ошибка при создании пароля",
		})
		return
	}*/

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
		lecturerID, lecturer.LecturerName, birthdaySQL, lecturer.NumberPhone, lecturer.Email, lecturer.Password, lecturer.FacultyId)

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
	var maxID int
	err := db.QueryRow("SELECT MAX(lecturer_id) FROM lecturers").Scan(&maxID)
	if err != nil {
		return 1
	}
	return maxID + 1
}

func showDashboard(c *gin.Context) {
	// Проверяем авторизацию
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

func handleLogout(c *gin.Context) {
	// Удаляем куки
	c.SetCookie("lecturer_id", "", -1, "/", "", false, true)
	c.SetCookie("lecturer_name", "", -1, "/", "", false, true)
	c.SetCookie("lecturer_email", "", -1, "/", "", false, true)

	c.Redirect(http.StatusFound, "/login")
}
