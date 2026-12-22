package httpx

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
	"github.com/labstack/echo/v5"
)

var validatorObj = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	// Use the JSON name in messages: "title", not "Title".
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	// notblank rejects text that is only spaces, which required accepts.
	if err := v.RegisterValidation("notblank", validators.NotBlank); err != nil {
		panic(err) // only possible if the tag name is invalid
	}
	return v
}

// invalid returns a 400 error in the standard response format.
func invalid(desc string) error {
	return NewError(http.StatusBadRequest, CodeInvalidRequest, desc)
}

/*
Validate struct with tag, of request body, param, query, etc.
*/
func validateStructWithTags(data interface{}) error {
	errs := validatorObj.Struct(data)
	if errs != nil {
		for _, err := range errs.(validator.ValidationErrors) {
			if err != nil {
				// errMsg := fmt.Sprintf("Field '%s' : '%v' | Needs to pass '%s' validation", err.Field(), err.Value(), err.Tag())
				errMsg := fmt.Sprintf("Field '%s' | Needs to pass '%s' validation", err.Field(), err.Tag())
				return invalid(errMsg)
			}
		}
	}

	return nil
}

/*
Validate uuid string input
*/
func ValidateUUID(uuid string) error {
	err := validatorObj.Var(uuid, "required,uuid")
	if err != nil {
		return invalid("Invalid uuid")
	}

	return nil
}

func ParseAndValidateBody(ctx *echo.Context, out any) error {
	if err := ctx.Bind(out); err != nil {
		return invalid("bad request can not binding")
	}
	return validateStructWithTags(out)
}
