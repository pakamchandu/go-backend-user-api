# Reasoning and Approach

## Overview
I built this project as a RESTful backend API using Go (Golang), Fiber, and PostgreSQL.
The application manages user data such as name and date of birth, and calculates the
user’s age dynamically while fetching user details.

## Design Decisio
- I used GoFiber as the web framework because it is lightweight and easy to understand for learning Go.
- PostgreSQL was used to store user data in a structured and reliable way.
- The date of birth is stored in the database, and age is calculated dynamically using Go’s time package.
- Age is not stored in the database to avoid storing derived data.
- The code is structured using handlers and services to keep responsibilities clear and readable.

## API Flow
Client Request → Fiber Route → Handler → Database → Service (Age Calculation) → Response

## Implemented APIs
- POST /users → Creates a new user
- GET /users/:id → Fetches a user by ID with dynamically calculated age
- GET /users → Lists all users with calculated age
- PUT /users/:id → Updates user details
- DELETE /users/:id → Deletes a user by ID

## Key Learning
This task helped me learn the basics of Go, understand REST API development,
work with PostgreSQL, and implement backend concepts while adapting to a new language.
