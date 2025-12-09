package domain

import "github.com/sutantodadang/nullish"

type User struct {
	Full_name string
	Email     string
}

type UserLoan struct {
	Loan_id           string
	Customer_id       string
	Loan_alias        string
	Loan_amount       int
	Loan_payback      int
	Company_id        nullish.NullUUID
	Underwriting_time string
	Company_name      string
	Full_name         string
}

type UserLoanDetail struct {
	Loan_id           string
	Customer_id       string
	Loan_alias        string
	Loan_amount       int
	Loan_payback      int
	Company_id        nullish.NullUUID
	Underwriting_time nullish.NullTime
	Full_name         string
}

type UserLoanStatus struct {
	TotalData int
}

type UserLoanAmmount struct {
	TotalAmmount int64
}
