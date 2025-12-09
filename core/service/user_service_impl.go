package service

import (
	repository "gins/core/repository/user"
	"gins/helper"
	"gins/model/web"
)

type UserServiceImpl struct {
	repo repository.UserRepository
}

func (s *UserServiceImpl) FindById(id string) web.USER_LOAN_DETAIL_RESPONSE {
	user, err := s.repo.FindById(id)

	if err != nil {
		panic(err)
	}

	return web.USER_LOAN_DETAIL_RESPONSE(user)
}

func (s *UserServiceImpl) FindByAll() []web.USER_RESPONSE {

	users, err := s.repo.FindByAll()

	if err != nil {
		panic(err)
	}

	return helper.ToUserResponses(users)
}

func (s *UserServiceImpl) FindByLoan(limit int) []web.USER_LOAN_RESPONSE {
	users, err := s.repo.FindByLoan(limit)

	if err != nil {
		panic(err)
	}

	return helper.ToUserLoanResponses(users)
}

func (s *UserServiceImpl) GetTotalByStatus(status int) web.USER_LOAN_STATUS_RESPONSE {

	loan := s.repo.GetTotalByStatus(status)

	return web.USER_LOAN_STATUS_RESPONSE(loan)

}

func (s *UserServiceImpl) GetTotalLoanAmmount(status int) web.USER_LOAN_AMMOUNT_RESPONSE {

	loan := s.repo.GetTotalLoanAmmount(status)

	return web.USER_LOAN_AMMOUNT_RESPONSE(loan)

}

func NewUserService(R repository.UserRepository) UserService {
	return &UserServiceImpl{repo: R}
}
