package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"

	"pr-reviewer-service/internal/config"
	"pr-reviewer-service/internal/handlers"
	"pr-reviewer-service/internal/repository"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()

	// Подключаемся к базе данных
	db, err := connectDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Connected to database successfully")

	// Инициализируем репозитории
	teamRepo := repository.NewTeamRepository(db)
	userRepo := repository.NewUserRepository(db)
	prRepo := repository.NewPRRepository(db)

	// Инициализируем обработчики
	teamHandler := handlers.NewTeamHandler(teamRepo)
	userHandler := handlers.NewUserHandler(userRepo, prRepo)
	prHandler := handlers.NewPRHandler(prRepo, userRepo)

	// Настраиваем маршруты
	router := mux.NewRouter()

	// Маршруты команд
	router.HandleFunc("/team/add", teamHandler.AddTeam).Methods("POST")
	router.HandleFunc("/team/get", teamHandler.GetTeam).Methods("GET")

	// Маршруты пользователей
	router.HandleFunc("/users/setIsActive", userHandler.SetIsActive).Methods("POST")
	router.HandleFunc("/users/getReview", userHandler.GetUserReviews).Methods("GET")

	// Маршруты Pull Request'ов
	router.HandleFunc("/pullRequest/create", prHandler.CreatePR).Methods("POST")
	router.HandleFunc("/pullRequest/merge", prHandler.MergePR).Methods("POST")
	router.HandleFunc("/pullRequest/reassign", prHandler.ReassignReviewer).Methods("POST")

	// Проверка здоровья сервиса
	router.HandleFunc("/health", healthCheck).Methods("GET")

	// Применяем middleware
	router.Use(loggingMiddleware)
	router.Use(recoveryMiddleware)

	// Запускаем сервер
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Starting server on %s", addr)

	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// connectDB устанавливает соединение с БД с повторными попытками
func connectDB(cfg *config.Config) (*sql.DB, error) {
	dsn := cfg.GetDSN()

	var db *sql.DB
	var err error

	// Пытаемся подключиться до 30 раз с задержкой в 1 секунду
	for i := 0; i < 30; i++ {
		db, err = sql.Open("postgres", dsn)
		if err != nil {
			log.Printf("Failed to open database connection: %v", err)
			time.Sleep(1 * time.Second)
			continue
		}

		err = db.Ping()
		if err == nil {
		// Соединение успешно
		db.SetMaxOpenConns(25)
			db.SetMaxIdleConns(5)
			db.SetConnMaxLifetime(5 * time.Minute)
			return db, nil
		}

		log.Printf("Failed to ping database (attempt %d/30): %v", i+1, err)
		time.Sleep(1 * time.Second)
	}

	return nil, fmt.Errorf("failed to connect to database after 30 attempts: %w", err)
}

// healthCheck возвращает статус здоровья сервиса
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

// loggingMiddleware логирует HTTP запросы
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("%s %s started", r.Method, r.URL.Path)
		
		next.ServeHTTP(w, r)
		
		duration := time.Since(start)
		log.Printf("%s %s completed in %v", r.Method, r.URL.Path, duration)
	})
}

// recoveryMiddleware восстанавливает работу после паник
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error":{"code":"INTERNAL_ERROR","message":"internal server error"}}`))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
