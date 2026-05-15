# Golang Backend Authentication Assignment

## 📌 Project Overview
This project is a simple backend authentication system built using Golang (Fiber framework). It was developed as part of an internship assignment.

It includes:
- User Signup
- User Login
- JWT Authentication
- Role-based Authorization (Admin & User)
- Protected Routes

---

## 🛠️ Tech Stack
- Golang
- Fiber
- JWT (Authentication)
- bcrypt (Password hashing)
- In-memory storage (Map-based DB)

---

## 📂 Project Structure
golang-auth-assignment/
├── main.go
├── handlers/auth.go
├── middleware/jwt.go
├── models/user.go
└── database/db.go

---

## 🚀 How to Run

### 1. Install dependencies
```bash
go mod tidy

go run main.go

http://localhost:3000

📌 API Endpoints
1. Signup
POST /signup
2. Login
POST /login
3. Profile (Protected)
GET /profile
Authorization: Bearer <token>
4. Users (Admin only)
GET /users
Authorization: Bearer <token>