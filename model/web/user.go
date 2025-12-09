package web

import "github.com/sutantodadang/nullish"

type USER_RESPONSE struct {
	Full_name string `json:"fullname"`
	Email     string
}

type USER_LOAN_RESPONSE struct {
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

type USER_LOAN_DETAIL_RESPONSE struct {
	Loan_id           string
	Customer_id       string
	Loan_alias        string
	Loan_amount       int
	Loan_payback      int
	Company_id        nullish.NullUUID
	Underwriting_time nullish.NullTime
	Full_name         string
}

type USER_LOAN_STATUS_RESPONSE struct {
	TotalData int
}

type USER_LOAN_AMMOUNT_RESPONSE struct {
	TotalAmmount int64
}
