package security

import "golang.org/x/crypto/bcrypt"

const passwordCost = 10

func HashPassword(password string) (string, error) { // делает хеш пароля
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	if err != nil {
		return "", err
	}
	return string(hash), err
}

func CheckPassword(password, hash string) bool { // сравнивает пароль и разобранный хеш
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
