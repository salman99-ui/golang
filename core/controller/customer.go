package controller

import (
	"database/sql"
	repository "gins/core/repository/customer"
	service "gins/core/service/customer"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CustomerController interface {
	GetCustomers(c *gin.Context)
	GetCustomersById(c *gin.Context)
}

type CustomerControllerImpl struct {
	svc service.CustomerService
}

func (cont *CustomerControllerImpl) GetCustomers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	customers := cont.svc.GetCustomers(limit)

	c.JSON(http.StatusOK, customers)
}

func (cont *CustomerControllerImpl) GetCustomersById(c *gin.Context) {
	id := c.Param("id")
	customers := cont.svc.GetCustomersById(id)
	c.JSON(http.StatusOK, customers)
}

func NewCustomerController(db *sql.DB) CustomerController {

	CustomerRepository := repository.NewCustomerRepository(db)

	CustomerService := service.NewCustomerService(CustomerRepository)

	return &CustomerControllerImpl{svc: CustomerService}
}
