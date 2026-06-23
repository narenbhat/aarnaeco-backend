package validator

import (
	"fmt"
	"regexp"

	"github.com/go-playground/validator/v10"
)

type CustomValidator struct {
	validator *validator.Validate
}

func NewCustomValidator() *CustomValidator {
	validate := validator.New()
	
	// Register custom password complexity rule
	_ = validate.RegisterValidation("password_strength", validatePasswordStrength)
	
	return &CustomValidator{
		validator: validate,
	}
}

func (cv *CustomValidator) Validate(s interface{}) map[string]string {
	errs := make(map[string]string)
	
	err := cv.validator.Struct(s)
	if err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			field := err.Field()
			tag := err.Tag()
			
			switch tag {
			case "required":
				errs[field] = "This field is required"
			case "email":
				errs[field] = "Invalid email format"
			case "min":
				errs[field] = fmt.Sprintf("Must be at least %s characters long", err.Param())
			case "max":
				errs[field] = fmt.Sprintf("Must not be greater than %s characters long", err.Param())
			case "password_strength":
				errs[field] = "Password must be at least 10 characters long, contain at least one uppercase letter, one lowercase letter, one number, and one special character"
			default:
				errs[field] = fmt.Sprintf("Failed validation on: %s", tag)
			}
		}
	}
	
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// validatePasswordStrength verifies that the password is strong enough:
// At least 10 chars, uppercase, lowercase, numeric, special char.
func validatePasswordStrength(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 10 {
		return false
	}
	
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#\$%\^&\*\(\)_\+\-=\[\]\{\};':",\./<>\?~` + "`" + `|\\ ]`).MatchString(password)
	
	return hasUpper && hasLower && hasNumber && hasSpecial
}
