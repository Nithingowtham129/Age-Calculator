package utils

import (
	"database/sql"
	"errors"
	"log"
	"os"
	"time"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)


func NullStringToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}



func StringToNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func GenerateJWT(userID uint64, role string) (string, error) {

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", errors.New("missing JWT secret key")
	}

	expiresAt := time.Now().Add(time.Hour * 3).Unix()
    claims := jwt.MapClaims{
        "user_id": userID,
        "role":    role,
		"exp":     expiresAt,
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}

func ValidateToken(token string) (jwt.MapClaims ,error) {

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("missing JWT secret key")
	}

	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(token,claims,
	func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	return claims,nil
}

func FormatValidationErrors(err error) map[string]string {
	
	log.Println("Function FormatValidationErros called")

	errors := make(map[string]string)

	errs := err.(validator.ValidationErrors)

	for _,fe := range errs {
		field := fe.Field()
		e := GetMessage(fe.Field())
		errors[field] = e
	}

	return errors
}

func GetMessage(field string) string {

	s := ""
	switch field {
	case "Email":
		s = "email is required and must be in correct format"
	case "Name":
		s = "Name is required, length should be minimum 3 and maximum 50, should contains only letters"
	case "Role":
		s = "Role should be minimum 4 chars and maximum 5 chars"
	case "Password":
		s = "Password is required, minimum 5 characters and maximum 30"
	case "Dob":
		s = "Dob is required"
	case "Id":
		s = "Id is required"
	case "Line1":
		s = "Line1 is required and has minimum 5 characters"
    default:
        return field + " is required"
	}

	return s
}