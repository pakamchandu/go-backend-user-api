# Go Backend Development Task

## Overview
This project is a RESTful backend API developed using Go (Golang), GoFiber, and PostgreSQL.
It manages user data such as name and date of birth and calculates the user’s age dynamically
when fetching user details.

## Tech Stack
- Go (Golang)
- GoFiber
- PostgreSQL
- Postman (for API testing)

## Project Features
- Create a user with name and date of birth
- Fetch a user by ID with dynamically calculated age
- List all users with calculated age
- Update user details
- Delete a user

## Setup Instructions

### 1. Prerequisites
Make sure the following are installed:
- Go
- PostgreSQL
- VS Code
- Postman

### 2. Database Setup
Create a PostgreSQL database named:
---
users_db
---
Create the users table:
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL
);
---
### 3. Run the Application
Navigate to the project folder and run:
```bash
go run cmd/server/main.go
```

The server will start at:
```
http://localhost:3000
```

## API Endpoints

### Create User
POST `/users`

Request Body:
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID
GET `/users/:id`

### Get All Users
GET `/users`

### Update User
PUT `/users/:id`

Request Body:
```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User
DELETE `/users/:id`

## Notes
- Age is calculated dynamically using Go’s time package.
- Age is not stored in the database.
- All APIs were tested using Postman.
