package repository

import (
	"gins/model/domain"
)

type UserRepository interface {
	FindById(id string) (domain.UserLoanDetail, error)
	FindByAll() ([]domain.User, error)
	FindByLoan(limit int) ([]domain.UserLoan, error)
	GetTotalByStatus(status int) domain.UserLoanStatus
	GetTotalLoanAmmount(status int) domain.UserLoanAmmount
}
