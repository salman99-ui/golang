package error_custome

import (
	"fmt"
	"strings"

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

func CEM_Limit(fe validator.FieldError) string {
	switch fe.Tag() {
	case "min":
		return "Minimum limit 10"
	default:
		return ""
	}
}

func CEM_Limit_Map(error error) map[string]string {

	result := map[string]string{}

	errs := error.(validator.ValidationErrors)

	for _, fe := range errs {
		fmt.Print(fe.Tag())
		switch fe.Tag() {
		case "min":
			if fe.Field() == "Page" {
				result[strings.ToLower(fe.Field())] = fmt.Sprintf("Minimum page %s", fe.Param())
			} else {
				result[strings.ToLower(fe.Field())] = fmt.Sprintf("Minimum limit %s", fe.Param())
			}

		case "required":
			result[strings.ToLower(fe.Field())] = "Harus di isi!"
		default:
		}
	}

	return result
}
