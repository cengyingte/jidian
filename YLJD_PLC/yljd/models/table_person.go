package models

import (
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/scrypt"
)

type PersionInfo struct {
	User     string `json:"user"`
	Password string `json:"password"`
	//Jwtkey   string `json:"jwtkey"`
}

const (
	person_section = "person_setction"
)
const (
	person_user_key     = "person_user_key"
	person_password_key = "person_password_key"
	//person_jwtkey_key   = "person_jwtkey_key"
)

const (
	default_person_user     = "admin"
	default_person_password = "123456"
	//default_person_jwtkey   = "6edsa3"
)

func (p *PersionInfo) Read() {
	p.User = ReadTable(person_section, person_user_key)
	p.Password = ReadTable(person_section, person_password_key)
	//p.Jwtkey = ReadTable(person_section, person_jwtkey_key)
}
func (p *PersionInfo) Change() {
	flag := false
	last_personInfo := PersionInfo{}
	last_personInfo.Read()

	if last_personInfo.User != p.User {
		WriteTable(person_section, person_user_key, p.User)
		flag = true
	}
	if last_personInfo.Password != p.Password {
		WriteTable(person_section, person_password_key, p.Password)
		flag = true
	}
	//if last_personInfo.Jwtkey != p.Jwtkey {
	//	WriteTable(person_section, person_jwtkey_key, p.Jwtkey)
	//}
	if flag {
		SaveTableToFile()
	}
}

// 密码加密方法
func ScryptPw(password string) string {
	const KeyLen = 8
	salt := []byte{5, 48, 12, 33, 85, 6, 10, 9}

	HashPw, err := scrypt.Key([]byte(password), salt, 16384, 8, 1, KeyLen)
	if err != nil {
		fmt.Println(err)
	}
	finalPw := base64.StdEncoding.EncodeToString(HashPw)
	return finalPw
}

// 登录验证
func CheckLogin(username string, password string) int {
	persionInfo := PersionInfo{}
	persionInfo.Read()

	if persionInfo.User != username {
		return ERROR_USERNAME_NOT_EXIST //用户不存在
	}
	if ScryptPw(password) != persionInfo.Password {

		return ERROR_PASSWORD_WRONG //密码错误
	}

	return SUCCSE
}

func addDefaultPerson() {
	persionInfo := PersionInfo{
		User:     default_person_user,
		Password: ScryptPw(default_person_password),
		//Jwtkey:   default_person_jwtkey,
	}
	persionInfo.Change()
}
