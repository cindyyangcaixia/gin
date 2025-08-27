package utils

import "golang.org/x/crypto/bcrypt"

func B(v bool) *bool             { return &v }
func Int32(v int32) *int32       { return &v }
func Float64(v float64) *float64 { return &v }

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(hash string, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
