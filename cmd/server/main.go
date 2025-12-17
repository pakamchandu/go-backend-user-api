package main

import (
	"database/sql"
	"log"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
	"go-user-api/internal/handler"
)

func main() {

	db, err := sql.Open("postgres",
		"postgres://postgres:Ramanamma%4012@localhost:5432/users_db?sslmode=disable")

	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Database connection failed")
	}

	log.Println("Database connected successfully")

	app := fiber.New()

     userHandler := &handler.UserHandler{
	DB: db,
}

app.Post("/users", userHandler.CreateUser)
app.Get("/users/:id", userHandler.GetUserByID)
app.Get("/users", userHandler.GetAllUsers)
app.Put("/users/:id", userHandler.UpdateUser)
app.Delete("/users/:id", userHandler.DeleteUser)


	log.Fatal(app.Listen(":3000"))
}
