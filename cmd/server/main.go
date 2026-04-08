package main

import (
	"context"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	// PostgreSQL ドライバ。直接使わないが、ent が内部で使う
	_ "github.com/lib/pq"

	"github.com/Shu1F/go_todo/ent"
	"github.com/Shu1F/go_todo/internal/api"
	"github.com/Shu1F/go_todo/internal/handler"
	"github.com/Shu1F/go_todo/internal/repository"
	"github.com/Shu1F/go_todo/internal/usecase"
)

func main() {
	// ① DB に接続
	client, err := ent.Open("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=todo sslmode=disable")
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer client.Close()

	// テーブルを自動作成（マイグレーション）
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("failed to create schema: %v", err)
	}

	// ② 各層を組み立て（DI）
	repo := repository.NewTodoRepository(client)
	uc := usecase.NewTodoUsecase(repo)
	h := handler.NewTodoHandler(uc)

	// ③ Echo にハンドラを登録して起動
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	api.RegisterHandlers(e, h)

	e.Logger.Fatal(e.Start(":8080"))
}
