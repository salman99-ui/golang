package app

import (
	"database/sql"
	"gins/route"

	"github.com/gin-gonic/gin"
)

func InitService(r *gin.Engine, db *sql.DB) {

	route.InitLoanRoute(r, db)
	route.InitCustomerRoute(r, db)

}
