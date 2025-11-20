package main

import (
	"clean-go/internal/delivery/http/handler"
	"clean-go/internal/infrastructure/pgsql"
	"clean-go/internal/usecase"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		panic(err)
	}

	db, err := pgsql.Init()
	if err != nil {
		panic(err)
	}

	r := gin.Default()

	r.GET("/", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "Hello, World!")
	})

	jwt_secret := os.Getenv("JWT_SECRET")

	userRepo := pgsql.NewUserRepoPG(db)
	uc := usecase.NewAuthUsecas(userRepo, jwt_secret)
	handler.NewAuthHandler(r, uc)

	port := os.Getenv("PORT")
	r.Run(port)
}
