package web

import "time"

type WEB_RESPONSE_CUSTOMERS struct {
	CustomerId           string    `json:"customer_id" db:"customer_id"`
	CustomerStatus       int       `json:"customer_status"`
	Fullname             string    `json:"fullname"`
	Gender               int       `json:"gender"`
	IdentificationNumber string    `json:"identification_number"`
	PlaceOfBirth         string    `json:"place_of_birth"`
	DateOfBirth          time.Time `json:"date_of_birth"`
}

type CUSTOMERS_RESPONSE_WEB struct {
	CustomerId           string    `json:"customer_id" db:"customer_id"`
	CustomerStatus       int       `json:"customer_status"`
	Fullname             string    `json:"fullname"`
	Gender               int       `json:"gender"`
	IdentificationNumber string    `json:"identification_number"`
	PlaceOfBirth         string    `json:"place_of_birth"`
	DateOfBirth          time.Time `json:"date_of_birth"`
}

type CUSTOMERS_LIST_REQ struct {
	Limit int `form:"limit" binding:"required,min=10"`
	Page  int `form:"page" binding:"min=1"`
}
