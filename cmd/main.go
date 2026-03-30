package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"Amori/UserService/internal/database"
	"Amori/UserService/internal/handlers"
	"Amori/UserService/internal/repository"
	"Amori/UserService/internal/security"
	"Amori/UserService/internal/services"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, using system env")
	}

	db, err := database.New()
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer db.Close()

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is empty")
	}

	jwtExpiration := os.Getenv("JWT_EXPIRATION")
	if jwtExpiration == "" {
		jwtExpiration = "15m"
	}

	accessTTL, err := time.ParseDuration(jwtExpiration)
	if err != nil {
		log.Fatalf("invalid JWT_EXPIRATION: %v", err)
	}

	usersRepo := repository.NewUsersRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	tokenManager := security.NewJWTManager(jwtSecret, accessTTL)

	logoutService := services.NewLogoutService(sessionRepo, tokenManager)

	authService := services.NewAuthService(usersRepo, sessionRepo, tokenManager)
	authHandler := handlers.NewAuthHandler(authService, logoutService)

	userService := services.NewUserService(usersRepo)
	userHandler := handlers.NewUserHandler(userService)

	r := gin.Default()

	users := r.Group("/users")
	{
		users.GET("/me", userHandler.ShowUserInfo)
		users.POST("/me", userHandler.EditUserInfo)
	}

	auth := r.Group("/auth")
	{
		auth.POST("/logout", authHandler.Logout)
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
	}

	host := os.Getenv("SERVER_HOST")
	if host == "" {
		host = "localhost"
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8081"
	}

	addr := fmt.Sprintf("%s:%s", host, port)
	log.Printf("starting UserService on %s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
