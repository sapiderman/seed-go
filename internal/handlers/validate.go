package handlers

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/sapiderman/seed-go/internal/connector"
)

// validateNewUser mirrors the constraints previously declared with govalidator tags on connector.NewUser.
func validateNewUser(u *connector.NewUser) error {
	if u.Name == "" || u.Email == "" || u.Mobile == "" || u.Password == "" {
		return errors.New("missing required fields")
	}
	addr, err := mail.ParseAddress(u.Email)
	if err != nil || addr.Address != u.Email {
		return fmt.Errorf("invalid email: %q", u.Email)
	}
	if strings.Trim(u.Mobile, "0123456789") != "" {
		return fmt.Errorf("mobile must be numeric: %q", u.Mobile)
	}
	if len(u.Password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	return nil
}
