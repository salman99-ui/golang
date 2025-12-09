package route

import (
	"database/sql"
	"fmt"
	"gins/core/controller"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Person struct {
	Id   string `form:"id" uri:"id"`
	Name string `form:"name" uri:"name"`
}

func InitCustomerRoute(r *gin.Engine, db *sql.DB) {

	cont := controller.NewCustomerController(db)

	r.GET("/customers", cont.GetCustomers)
	r.GET("/customers/:id", cont.GetCustomersById)
	r.POST("/customers", func(c *gin.Context) {

		person := Person{}

		err := c.ShouldBind(&person)

		if err != nil {
			fmt.Println(err)
		}

		fmt.Println(person.Name)

		c.String(http.StatusOK, "Success")
	})
}
