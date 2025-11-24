package utils

import "github.com/go-playground/validator/v10"

func getErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "This field must be an email"
	case "min":
		return "Below minimum allowed"
	case "max":
		return "Above maximum allowed"
	case "gte":
		return "Must be greater than or equal to " + fe.Param()
	case "lte":
		return "Must be less than or equal to " + fe.Param()
	case "oneof":
		return "Must be one of: " + fe.Param()
	default:
		return "Invalid input"
	}
}

func FormatValidationErrors(ve validator.ValidationErrors) map[string][]string {
	output := make(map[string][]string)

	for _, fe := range ve {
		output[fe.Field()] = append(output[fe.Field()], getErrorMessage(fe))
	}

	return output
}
