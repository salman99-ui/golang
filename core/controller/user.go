package controller

import (
	"database/sql"
	"fmt"
	repository "gins/core/repository/user"
	"gins/core/service"
	"gins/model/web"
	error_custome "gins/validation/error"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserController interface {
	FindUser(c *gin.Context)
	FindAll(c *gin.Context)
	FindByLoan(c *gin.Context)
	GetTotalByStatus(c *gin.Context)
	GetTotalLoanAmmount(c *gin.Context)
}

type UserControllerImpl struct {
	svc service.UserService
}

func (cont *UserControllerImpl) FindUser(c *gin.Context) {

	id := c.Param("id")

	user := cont.svc.FindById(id)

	c.JSON(http.StatusOK, user)
}

func (cont *UserControllerImpl) FindAll(c *gin.Context) {
	users := cont.svc.FindByAll()

	c.JSON(http.StatusOK, users)
}

func (cont *UserControllerImpl) FindByLoan(c *gin.Context) {

	var req web.CUSTOMERS_LIST_REQ

	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(400, gin.H{"error": error_custome.CEM_Limit_Map(err)})
		return
	}

	fmt.Println(req)

	users := cont.svc.FindByLoan(req.Limit)

	c.JSON(http.StatusOK, users)
}

func (cont *UserControllerImpl) GetTotalByStatus(c *gin.Context) {

	status, _ := strconv.Atoi(c.Param("id"))

	users := cont.svc.GetTotalByStatus(status)

	c.JSON(http.StatusOK, users)
}

func (cont *UserControllerImpl) GetTotalLoanAmmount(c *gin.Context) {

	status, _ := strconv.Atoi(c.Param("id"))

	users := cont.svc.GetTotalLoanAmmount(status)

	c.JSON(http.StatusOK, users)
}

func NewUserController(db *sql.DB) UserController {

	repo := repository.NewUserRepository(db)

	svc := service.NewUserService(repo)

	return &UserControllerImpl{svc: svc}
}
