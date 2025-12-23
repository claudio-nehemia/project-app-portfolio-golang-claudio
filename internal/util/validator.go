package util

import (
	"errors"
	"regexp"
	"strings"
)

func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return errors.New("email tidak boleh kosong")
	}
	
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return errors.New("format email tidak valid")
	}
	
	return nil
}

func ValidateRequired(value, fieldName string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New(fieldName + " tidak boleh kosong")
	}
	return nil
}

func ValidateMinLength(value, fieldName string, minLength int) error {
	if len(strings.TrimSpace(value)) < minLength {
		return errors.New(fieldName + " minimal harus " + string(rune(minLength+'0')) + " karakter")
	}
	return nil
}

func ValidateURL(url, fieldName string) error {
	if url == "" {
		return nil
	}
	
	urlRegex := regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`)
	if !urlRegex.MatchString(url) {
		return errors.New(fieldName + " format URL tidak valid")
	}
	
	return nil
}