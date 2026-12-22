package types

import (
	"net/mail"
	"strings"
)

// IsValidEmail проверяет, что строка является корректным email-адресом.
func IsValidEmail(value string) bool {
	email := strings.TrimSpace(value)
	if email == "" || len(email) > 254 {
		return false
	}

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}

	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 {
		return false
	}

	domain := email[at+1:]
	if !strings.Contains(domain, ".") ||
		strings.HasPrefix(domain, ".") ||
		strings.HasSuffix(domain, ".") {
		return false
	}

	return true
}
