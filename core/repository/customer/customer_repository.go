package repository

import "gins/model/domain"

type CustomerRepository interface {
	GetCustomers(limit int) []domain.Customers
	FindById(id string) domain.Customers
}
