package request

import "github.com/go-playground/validator/v10"

func ValidationErrorText(word validator.FieldError) string {
	switch word.Tag() {
	case "required":
		return word.Field() + " is required"
	case "email":
		return word.Field() + " must be a valid email"
	case "main":
		return word.Field() + " must be at least"
	case "max":
		return word.Field() + " must be a at most"
	}
	return word.Field() + " is not valid"
}
