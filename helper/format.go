package helper

import (
	"gins/model/domain"
	"gins/model/web"
)

func ToUserResponses(student []domain.User) []web.USER_RESPONSE {

	students := []web.USER_RESPONSE{}

	for _, v := range student {
		students = append(students, web.USER_RESPONSE(v))
	}

	return students
}

func ToUserLoanResponses(student []domain.UserLoan) []web.USER_LOAN_RESPONSE {

	students := []web.USER_LOAN_RESPONSE{}

	for _, v := range student {
		students = append(students, web.USER_LOAN_RESPONSE(v))
	}

	return students
}

func ToCustomerResponses(student []domain.Customers) []web.WEB_RESPONSE_CUSTOMERS {

	customers := []web.WEB_RESPONSE_CUSTOMERS{}

	for _, v := range student {
		customers = append(customers, web.WEB_RESPONSE_CUSTOMERS(v))
	}

	return customers
}
