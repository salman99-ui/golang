package service

import (
	"gins/model/web"
)

type UserService interface {
	FindById(id string) web.USER_LOAN_DETAIL_RESPONSE
	FindByAll() []web.USER_RESPONSE
	FindByLoan(limit int) []web.USER_LOAN_RESPONSE
	GetTotalByStatus(status int) web.USER_LOAN_STATUS_RESPONSE
	GetTotalLoanAmmount(status int) web.USER_LOAN_AMMOUNT_RESPONSE
}
