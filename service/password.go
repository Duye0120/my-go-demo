package service

import "golang.org/x/crypto/bcrypt"

func HashPassword(pwd string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(hashedPwd, plainPws string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(plainPws))
	return err == nil
}
