package service

import "gins/model/web"

type CustomerService interface {
	GetCustomers(limit int) []web.WEB_RESPONSE_CUSTOMERS
	GetCustomersById(id string) web.CUSTOMERS_RESPONSE_WEB
}
