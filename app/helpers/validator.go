package helpers

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New()

func ValidateStruct(s interface{}) map[string]string {
	errors := make(map[string]string)
	err := Validate.Struct(s)
	if err == nil {
		return errors
	}

	for _, e := range err.(validator.ValidationErrors) {
		field := strings.ToLower(e.Field())
		label := formatFieldLabel(e.Field())

		switch e.Tag() {
		case "required":
			errors[field] = fmt.Sprintf("%s wajib diisi.", label)
		case "min":
			errors[field] = fmt.Sprintf("%s minimal %s.", label, e.Param())
		case "max":
			errors[field] = fmt.Sprintf("%s maksimal %s karakter.", label, e.Param())
		case "gt":
			errors[field] = fmt.Sprintf("%s harus lebih besar dari %s.", label, e.Param())
		case "oneof":
			errors[field] = fmt.Sprintf("%s harus salah satu dari: %s.", label, strings.ReplaceAll(e.Param(), " ", ", "))
		default:
			errors[field] = fmt.Sprintf("%s tidak valid.", label)
		}
	}
	return errors
}

func formatFieldLabel(field string) string {
	switch field {
	case "Nama":
		return "Nama menu"
	case "Kategori":
		return "Kategori"
	case "Harga":
		return "Harga"
	case "NamaPelanggan":
		return "Nama pelanggan"
	case "Meja":
		return "Nomor meja"
	case "Status":
		return "Status pesanan"
	default:
		return field
	}
}