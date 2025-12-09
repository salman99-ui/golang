package domain

import "time"

type Customers struct {
	CustomerId           string
	CustomerStatus       int
	Fullname             string
	Gender               int
	IdentificationNumber string
	PlaceOfBirth         string
	DateOfBirth          time.Time
}
