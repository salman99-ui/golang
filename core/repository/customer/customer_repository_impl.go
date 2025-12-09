package repository

import (
	"database/sql"
	"fmt"
	query_cust "gins/core/repository/customer/query"
	"gins/model/domain"
)

type CustomerRepositoryImpl struct {
	db *sql.DB
}

func (repo *CustomerRepositoryImpl) GetCustomers(limit int) []domain.Customers {

	rows, _ := repo.db.Query(query_cust.SQL_GET_CUSTOMERS, limit)

	Customers := []domain.Customers{}

	for rows.Next() {

		Customer := domain.Customers{}

		rows.Scan(
			&Customer.CustomerId,
			&Customer.CustomerStatus,
			&Customer.Fullname,
			&Customer.Gender,
			&Customer.IdentificationNumber,
			&Customer.PlaceOfBirth,
			&Customer.DateOfBirth,
		)

		fmt.Println(Customer.Fullname)

		Customers = append(Customers, Customer)

	}

	return Customers

}

func (repo *CustomerRepositoryImpl) FindById(id string) domain.Customers {
	query := query_cust.SQL_GET_CUSTOMERS_BY_ID

	rows, _ := repo.db.Query(query, id)

	Customers := domain.Customers{}

	for rows.Next() {

		rows.Scan(
			&Customers.CustomerId,
			&Customers.CustomerStatus,
			&Customers.Fullname,
			&Customers.Gender,
			&Customers.IdentificationNumber,
			&Customers.PlaceOfBirth,
			&Customers.DateOfBirth,
		)

	}

	return Customers

}

func NewCustomerRepository(DB *sql.DB) CustomerRepository {
	return &CustomerRepositoryImpl{db: DB}
}
