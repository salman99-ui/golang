package test

import (
	"fmt"
	"gins/validation/function"
	"testing"

	"github.com/go-playground/validator/v10"
)

type LoginRequest struct {
	Username string `validate:"required"`
	Password string `validate:"required"`
}

type UpdateRequest struct {
	Username        string `validate:"required"`
	Password        string `validate:"required"`
	ConfirmPassword string `validate:"required,eqfield=Password"`
}

type Address struct {
	Location string `validate:"required,min=6"`
}

type Country struct {
	Province string `validate:"required"`
	City     string `validate:"required"`
}

type User struct {
	Username string    `validate:"required,min=6"`
	Address  Address   `validate:"required"`
	Age      int       `validate:"ageValid"`
	Hobies   []string  `validate:"dive,min=4"`
	Country  []Country `validate:"required,min=2,dive"`
}

type Age struct {
	Tahun int `validate:"ageValid"`
}

func CustomeErrorMsg(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required ", fe.Field())
	default:
		return ""
	}
}

func TestCustomeF(t *testing.T) {
	validate := validator.New()

	validate.RegisterValidation("ageValid", function.AgeValidation)

	user := Age{
		Tahun: 12,
	}

	err := validate.Struct(user)

	if err != nil {
		for _, v := range err.(validator.ValidationErrors) {
			fmt.Println(function.CEM_Age(v))
		}
	}
}

func TestCustomeReq(t *testing.T) {
	validate := validator.New()

	user := UpdateRequest{
		Username:        "",
		Password:        "joko",
		ConfirmPassword: "test",
	}

	err := validate.Struct(user)

	if err != nil {
		for _, v := range err.(validator.ValidationErrors) {
			fmt.Println(function.CEM_Update_Req(v))
		}
	}
}

func TestCustome(t *testing.T) {
	validate := validator.New()

	user := Address{Location: ""}

	err := validate.Struct(user)

	if err != nil {
		for _, v := range err.(validator.ValidationErrors) {
			fmt.Println(CustomeErrorMsg(v))
		}
	}
}

func TestVar(t *testing.T) {
	validate := validator.New()

	user := ""

	err := validate.Var(user, "required")

	if err != nil {
		fmt.Println(err.Error())
	}

	name := "joko"

	name2 := "jokos"

	err = validate.VarWithValue(name, name2, "eqfield")

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestParameter(t *testing.T) {

	validate := validator.New()

	age := 7

	err := validate.Var(age, "numeric,min=8,max=11")

	if err != nil {
		fmt.Println(err.Error())
	}

}

func TestStruct(t *testing.T) {
	validate := validator.New()

	request := LoginRequest{
		Username: "",
		Password: "",
	}

	err := validate.Struct(request)

	fmt.Println(err)

	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldErr := range validationErrors {
			fmt.Println("tag", fieldErr.Tag(), "with error", fieldErr.Error())
		}
	}
}

func TestUpdate(t *testing.T) {
	validate := validator.New()

	request := UpdateRequest{
		Username:        "sasasa",
		Password:        "sasasa",
		ConfirmPassword: "sasasa",
	}

	err := validate.Struct(request)

	fmt.Println(err)

	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldErr := range validationErrors {
			fmt.Println("tag", fieldErr.Tag(), "with error", fieldErr.Error())
		}
	}
}

func TestNested(t *testing.T) {
	validate := validator.New()

	Users := User{
		Username: "jokoko",
		Address: Address{
			Location: "testing",
		},
		Hobies: []string{"test"},
		Country: []Country{{Province: "x", City: "x"}, {
			Province: "a",
			City:     "b",
		}},
	}

	err := validate.Struct(Users)

	if err != nil {
		fmt.Println(err)
	}
}

func TestAlias(t *testing.T) {
	validate := validator.New()

	validate.RegisterAlias("varchar", "required,alpha,min=5")

	user := "user"

	err := validate.Var(user, "varchar")

	if err != nil {
		fmt.Println(err)
	}
}
