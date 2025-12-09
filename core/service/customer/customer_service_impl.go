package service

import (
	repository "gins/core/repository/customer"
	"gins/helper"
	"gins/model/web"
)

type CustomerServiceImpl struct {
	r repository.CustomerRepository
}

func (svc *CustomerServiceImpl) GetCustomers(limit int) []web.WEB_RESPONSE_CUSTOMERS {

	customers := svc.r.GetCustomers(limit)

	return helper.ToCustomerResponses(customers)

}

func (svc *CustomerServiceImpl) GetCustomersById(id string) web.CUSTOMERS_RESPONSE_WEB {

	customers := svc.r.FindById(id)

	return web.CUSTOMERS_RESPONSE_WEB(customers)

}

func NewCustomerService(repo repository.CustomerRepository) CustomerService {
	return &CustomerServiceImpl{r: repo}
}
