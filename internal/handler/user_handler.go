package handler

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"go-user-api/internal/service"
)



type UserHandler struct {
	DB *sql.DB
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	type Request struct {
		Name string `json:"name"`
		Dob  string `json:"dob"`
	}

	var body Request

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).SendString("Invalid request body")
	}

	_, err := h.DB.Exec(
		"INSERT INTO users (name, dob) VALUES ($1, $2)",
		body.Name,
		body.Dob,
	)

	if err != nil {
		return c.Status(500).SendString("Database insert failed")
	}

	return c.SendString("User created successfully")
}
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {

	// 1. Get id from URL
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).SendString("Invalid user id")
	}

	// 2. Query database
	row := h.DB.QueryRow(
		"SELECT id, name, dob FROM users WHERE id = $1",
		id,
	)

	var userID int
	var name string
	var dob time.Time

	err = row.Scan(&userID, &name, &dob)
	if err == sql.ErrNoRows {
		return c.Status(404).SendString("User not found")
	}
	if err != nil {
		return c.Status(500).SendString("Database error")
	}

	// 3. Calculate age
	age := service.CalculateAge(dob)

	// 4. Send response
	return c.JSON(fiber.Map{
		"id":   userID,
		"name": name,
		"dob":  dob.Format("2006-01-02"),
		"age":  age,
	})
}
 func (h *UserHandler) GetAllUsers(c *fiber.Ctx) error {

	rows, err := h.DB.Query("SELECT id, name, dob FROM users")
	if err != nil {
		return c.Status(500).SendString("Database error")
	}
	defer rows.Close()

	var users []fiber.Map

	for rows.Next() {
		var id int
		var name string
		var dob time.Time

		err := rows.Scan(&id, &name, &dob)
		if err != nil {
			return c.Status(500).SendString("Scan error")
		}

		age := service.CalculateAge(dob)

		users = append(users, fiber.Map{
			"id":   id,
			"name": name,
			"dob":  dob.Format("2006-01-02"),
			"age":  age,
		})
	}

	return c.JSON(users)
}
 func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {

	// 1. Get id from URL
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).SendString("Invalid user id")
	}

	// 2. Read request body
	type Request struct {
		Name string `json:"name"`
		Dob  string `json:"dob"`
	}

	var body Request
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).SendString("Invalid request body")
	}

	// 3. Update database
	result, err := h.DB.Exec(
		"UPDATE users SET name = $1, dob = $2 WHERE id = $3",
		body.Name,
		body.Dob,
		id,
	)
	if err != nil {
		return c.Status(500).SendString("Database update failed")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return c.Status(404).SendString("User not found")
	}

	return c.SendString("User updated successfully")
}
 func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {

	// 1. Get id from URL
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).SendString("Invalid user id")
	}

	// 2. Delete from database
	result, err := h.DB.Exec(
		"DELETE FROM users WHERE id = $1",
		id,
	)
	if err != nil {
		return c.Status(500).SendString("Database delete failed")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return c.Status(404).SendString("User not found")
	}

	return c.SendString("User deleted successfully")
}
