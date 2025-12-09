package main

import (
	"fmt"
	Initialization "gins/app"
	"gins/database/pg"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Person struct {
	Id   string `form:"id" uri:"id"`
	Name string `form:"name" uri:"name"`
}

func GenerateToken() (string, error) {

	var jwtSecret = []byte("SUPER_SECRET_KEY") // use env variable in production

	claims := jwt.MapClaims{
		"sub": "testing",
		"exp": time.Now().Add(time.Hour * 2).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtSecret)
}

func Auth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		v := ctx.GetHeader("authorization")
		fmt.Println(v)
		if v == "" {
			ctx.Abort()
		}
		ctx.Next()
	}
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("authorization")

		if header == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authorized"})
			c.Abort()
			return
		}

		tokenStr := header[len("Bearer "):]

		//validate

		jwtSecret := []byte("SUPER_SECRET_KEY") // use env variable in production

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func main() {

	db := pg.NewDb()

	r := gin.Default()

	r.Use(Auth())

	// define route

	Initialization.InitService(r, db)

	r.Run()
}
