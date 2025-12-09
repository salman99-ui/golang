package pg

import (
	"database/sql"
	"fmt"
	"gins/config"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func NewDb() *sql.DB {
	connStr := fmt.Sprintf("postgresql://salman:JTiMXDyPw1YqBo2V@%s/svcode-core-dev?sslmode=disable", config.Config.DbURL)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		fmt.Println(err)
	}

	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(2)
	db.SetConnMaxIdleTime(5 * time.Minute)
	db.SetConnMaxLifetime(60 * time.Minute)

	return db
}

func DbMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	}
}
