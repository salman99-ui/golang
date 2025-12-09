package route

import (
	"database/sql"
	"gins/core/controller"

	"github.com/gin-gonic/gin"
)

func InitLoanRoute(r *gin.Engine, db *sql.DB) {

	cont := controller.NewUserController(db)

	r.GET("/loan/:id", cont.FindUser)
	r.GET("/all", cont.FindAll)
	r.GET("/loan", cont.FindByLoan)
	r.GET("/loan/status/:id", cont.GetTotalByStatus)
	r.GET("/loan/amount/:id", cont.GetTotalLoanAmmount)
}
