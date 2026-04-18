// Project: Auth Service
// Build a JWT-based authentication service with:
//   - POST /register  — hash password with bcrypt, store user
//   - POST /login     — verify password, return JWT
//   - GET  /me        — protected route, validate JWT from Authorization header
//
// Suggested packages:
//   go get github.com/gin-gonic/gin
//   go get github.com/golang-jwt/jwt/v5
//   go get golang.org/x/crypto   (bcrypt)
//   go get gorm.io/gorm gorm.io/driver/postgres
package main

import "fmt"

func main() {
	fmt.Println("Project: Auth Service — implement JWT auth with Gin + GORM")
}
