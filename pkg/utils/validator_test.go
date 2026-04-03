package utils

import (
	"errors"
	"reflect"
	"testing"

	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

func TestGetValidationErrors_ValidationError(t *testing.T) {
	validate := validator.New()
	type TestStruct struct {
		Email string `validate:"required,email"`
	}

	err := validate.Struct(TestStruct{Email: "invalid-email"})
	result := GetValidationErrors(err)

	assert.NotEmpty(t, result)
	assert.Contains(t, result, "email")
	assert.Contains(t, result, "valid email")
}

func TestGetValidationErrors_RequiredError(t *testing.T) {
	validate := validator.New()
	type TestStruct struct {
		Name string `validate:"required"`
	}

	err := validate.Struct(TestStruct{Name: ""})
	result := GetValidationErrors(err)

	assert.NotEmpty(t, result)
	assert.Contains(t, result, "Name")
	assert.Contains(t, result, "required")
}

func TestGetValidationErrors_MinError(t *testing.T) {
	validate := validator.New()
	type TestStruct struct {
		Password string `validate:"min=8"`
	}

	err := validate.Struct(TestStruct{Password: "short"})
	result := GetValidationErrors(err)

	assert.NotEmpty(t, result)
	assert.Contains(t, result, "Password")
	assert.Contains(t, result, "at least")
	assert.Contains(t, result, "8")
}

func TestGetValidationErrors_MaxError(t *testing.T) {
	validate := validator.New()
	type TestStruct struct {
		Name string `validate:"max=10"`
	}

	err := validate.Struct(TestStruct{Name: "ThisNameIsWayTooLong"})
	result := GetValidationErrors(err)

	assert.NotEmpty(t, result)
	assert.Contains(t, result, "Name")
	assert.Contains(t, result, "at most")
	assert.Contains(t, result, "10")
}

func TestGetValidationErrors_MultipleErrors(t *testing.T) {
	validate := validator.New()
	type TestStruct struct {
		Email    string `validate:"required,email"`
		Password string `validate:"required,min=8"`
		Name     string `validate:"required,max=10"`
	}

	err := validate.Struct(TestStruct{
		Email:    "invalid-email",
		Password: "short",
		Name:     "ThisNameIsWayTooLong",
	})
	result := GetValidationErrors(err)

	assert.NotEmpty(t, result)
	assert.Contains(t, result, "; ") // Multiple errors separated by semicolon
	assert.Contains(t, result, "Email")
	assert.Contains(t, result, "Password")
	assert.Contains(t, result, "Name")
}

func TestGetValidationErrors_NonValidationError(t *testing.T) {
	customError := errors.New("custom error message")
	result := GetValidationErrors(customError)

	assert.Equal(t, "custom error message", result)
}

func TestGetValidationErrors_NilError(t *testing.T) {
	result := GetValidationErrors(nil)

	assert.Equal(t, "", result)
}

func TestFormatFieldError_Required(t *testing.T) {
	err := &mockFieldError{
		field: "email",
		tag:   "required",
	}

	result := formatFieldError(err)

	assert.Equal(t, "email is required", result)
}

func TestFormatFieldError_Email(t *testing.T) {
	err := &mockFieldError{
		field: "user_email",
		tag:   "email",
	}

	result := formatFieldError(err)

	assert.Equal(t, "user_email must be a valid email", result)
}

func TestFormatFieldError_Min(t *testing.T) {
	err := &mockFieldError{
		field: "password",
		tag:   "min",
		param: "8",
	}

	result := formatFieldError(err)

	assert.Equal(t, "password must be at least 8 characters", result)
}

func TestFormatFieldError_Max(t *testing.T) {
	err := &mockFieldError{
		field: "username",
		tag:   "max",
		param: "20",
	}

	result := formatFieldError(err)

	assert.Equal(t, "username must be at most 20 characters", result)
}

func TestFormatFieldError_UnknownTag(t *testing.T) {
	err := &mockFieldError{
		field: "field",
		tag:   "custom",
	}

	result := formatFieldError(err)

	assert.Equal(t, "field failed on custom validation", result)
}

// mockFieldError is a mock implementation of validator.FieldError for testing
type mockFieldError struct {
	field string
	tag   string
	param string
}

func (m *mockFieldError) Tag() string {
	return m.tag
}

func (m *mockFieldError) ActualTag() string {
	return m.tag
}

func (m *mockFieldError) Namespace() string {
	return ""
}

func (m *mockFieldError) StructureNamespace() string {
	return ""
}

func (m *mockFieldError) Field() string {
	return m.field
}

func (m *mockFieldError) StructNamespace() string {
	return ""
}

func (m *mockFieldError) StructField() string {
	return ""
}

func (m *mockFieldError) Parameter() string {
	return m.param
}

func (m *mockFieldError) Kind() reflect.Kind {
	return reflect.String
}

func (m *mockFieldError) Type() reflect.Type {
	return reflect.TypeOf("")
}

func (m *mockFieldError) Value() interface{} {
	return ""
}

func (m *mockFieldError) TagName() string {
	return ""
}

func (m *mockFieldError) Param() string {
	return m.param
}

func (m *mockFieldError) Translate(ut ut.Translator) string {
	return ""
}

func (m *mockFieldError) Error() string {
	return ""
}
