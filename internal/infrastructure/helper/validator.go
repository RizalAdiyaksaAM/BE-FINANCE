package helper

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidateStruct(s interface{}) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var messages []string
	for _, e := range err.(validator.ValidationErrors) {
		switch e.Tag() {
		case "required":
			messages = append(messages, fmt.Sprintf("Field '%s' wajib diisi", e.Field()))
		case "email":
			messages = append(messages, fmt.Sprintf("Field '%s' harus berformat email yang valid", e.Field()))
		case "min":
			messages = append(messages, fmt.Sprintf("Field '%s' minimal %s karakter", e.Field(), e.Param()))
		case "max":
			messages = append(messages, fmt.Sprintf("Field '%s' maksimal %s karakter", e.Field(), e.Param()))
		default:
			messages = append(messages, fmt.Sprintf("Field '%s' tidak valid", e.Field()))
		}
	}

	return fmt.Errorf("%s", strings.Join(messages, "; "))
}
