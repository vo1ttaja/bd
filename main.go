package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"web/handlers"
	"web/models"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

var db *sql.DB

// создаём конфигурацию для подключения БД
func loadConfig() models.Config {
	return models.Config{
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

	handlers.SetDB(db)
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

	router.GET("/login", handlers.ShowLoginPage)
	router.POST("/login", handlers.HandleLogin)
	router.GET("/register", handlers.ShowRegisterPage)
	router.POST("/register", handlers.HandleRegister)

	authorized := router.Group("/")
	authorized.Use(handlers.AuthMiddleware())
	{
		authorized.GET("/dashboard", handlers.ShowDashboard)
		authorized.GET("/about", handlers.ShowAboutPage)
		authorized.GET("/exams", handlers.ShowExamsPage)
		authorized.GET("/exams/list", handlers.ListExams)
		authorized.POST("/exams/add", handlers.AddExam)
		authorized.PUT("/exams/update/:id", handlers.UpdateExam)
		authorized.DELETE("/exams/delete/:id", handlers.DeleteExam)
		authorized.GET("/students", handlers.ShowStudentsPage)
		authorized.GET("/students/list", handlers.ListStudents)
		authorized.POST("/students/add", handlers.AddStudent)
		authorized.PUT("/students/update/:id", handlers.UpdateStudent)
		authorized.DELETE("/students/delete/:id", handlers.DeleteStudent)
		authorized.GET("/statements", handlers.ShowStatementsPage)
		authorized.GET("/statements/list", handlers.ListStatements)
		authorized.GET("/statements/students", handlers.GetStudentsList)
		authorized.GET("/statements/exams", handlers.GetExamsList)
		authorized.GET("/statements/ratings", handlers.GetStudentRatings)
		authorized.POST("/statements/add", handlers.AddStatement)
		authorized.PUT("/statements/update/:id", handlers.UpdateStatement)
		authorized.DELETE("/statements/delete/:id", handlers.DeleteStatement)
		authorized.GET("/logout", handlers.HandleLogout)
	}

	// Запуск сервера
	port := getEnv("PORT", "8080")
	fmt.Printf("Server started on http://localhost:%s\n", port)
	err := router.Run(":" + port)
	if err != nil {
		return
	}
}
