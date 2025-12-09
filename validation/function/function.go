package function

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func CEM_Update_Req(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required ", fe.Field())
	case "eqfield":
		return fmt.Sprintf("%s Konfirmasi Password Tidak Sama", fe.Field())
	default:
		return ""
	}
}

func CEM_Age(fe validator.FieldError) string {
	switch fe.Tag() {
	case "ageValid":
		return "Minimum age 18 and maksimum 18"
	default:
		return ""
	}
}

func AgeValidation(fe validator.FieldLevel) bool {
	age := fe.Field().Int()

	return age >= 18 && age <= 60
}
