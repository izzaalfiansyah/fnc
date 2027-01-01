package password

import "golang.org/x/crypto/bcrypt"

func Hash(value string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(value), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

func Verify(hashedValue string, value string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedValue), []byte(value))

	return err == nil
}
