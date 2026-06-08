package models

import (
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/scrypt"
	"gorm.io/gorm"
)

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

type UserManger struct {
	gorm.Model
	Username string `form:"username" gorm:"type:varchar(20);not null" json:"username" validate:"required,min=4,max=12" label:"用户名"`
	Password string `form:"password" gorm:"type:varchar(20);not null" json:"password" validate:"required,min=6,max=20" label:"密码"`
	Role     int    `gorm:"type:int;DEFAULT:2" json:"role" validate:"required,gte=2" label:"角色码"`
}

func addDefaultUser() {
	if !DB.Migrator().HasTable(&UserManger{}) {
		DB.Migrator().CreateTable(&UserManger{})
		user := UserManger{
			Username: "xmrbiadmin",
			Password: "Dk2!@Jn.",
			Role:     1,
		}
		user.Create()
	}
	DB.AutoMigrate(&UserManger{})

}

// Create 创建标签记录
func (data *UserManger) Create() int {
	data.Password = ScryptPw(data.Password)
	err := DB.Create(data).Error
	if err != nil {
		return ERROR //
	}
	return SUCCSE
}

// 查询单个用户
func GetUserInfo(id int) (UserManger, int) {
	var user UserManger
	err := DB.Where("id = ?", id).First(&user).Error
	if err != nil {
		return user, ERROR
	}
	return user, SUCCSE
}

// 查询用户列表
func GetUsers(username string, pageSize int, pageNum int) ([]UserManger, int64) {
	var users []UserManger
	var total int64

	if username != "" {
		DB.Select("id,username,role").Where("username LIKE ?", "%"+username+"%").Limit(pageSize).Offset((pageNum - 1) * pageSize).Find(&users)
		DB.Model(&users).Where(
			"username LIKE ?", "%"+username+"%",
		).Count(&total)
		return users, total
	}
	DB.Select("id,username,role").Limit(pageSize).Offset((pageNum - 1) * pageSize).Find(&users)
	DB.Model(&users).Count(&total)

	var dberr error
	if dberr == gorm.ErrRecordNotFound {
		return nil, 0
	}
	return users, total

}

// 查询所有用户
func GetAllUsers() ([]UserManger, int64) {
	var users []UserManger
	var total int64

	DB.Select("id,username,role").Find(&users)
	DB.Model(&users).Count(&total)

	var dberr error
	if dberr == gorm.ErrRecordNotFound {
		return nil, 0
	}
	return users, total

}

// 编辑用户
func EditUser(id int, data *UserManger) int {
	var user UserManger
	var maps = make(map[string]interface{})
	maps["username"] = data.Username
	maps["role"] = data.Role
	err := DB.Model(&user).Where("id = ?", id).Updates(maps).Error
	if err != nil {
		return ERROR
	}
	return SUCCSE
}

// 重置密码
func ResetPwd(id int) int {
	err := DB.Model(&UserManger{}).Where("id = ?", id).Update("password", ScryptPw("123456")).Error
	if err != nil {
		return ERROR
	}
	return SUCCSE
}

// 密修改码
func ChangePwd(id int, user *UserManger) int {
	err := DB.Model(&UserManger{}).Where("id = ?", id).Update("password", ScryptPw(user.Password)).Error
	if err != nil {
		return ERROR
	}
	return SUCCSE
}

// 删除用户
func DeleteUser(id int) int {
	var user UserManger
	err := DB.Where("id = ?", id).Delete(&user).Error
	if err != nil {
		return ERROR
	}
	return SUCCSE
}

// 登录验证
func CheckLogin(username string, password string) int {
	var user UserManger
	DB.Where("username = ?", username).First(&user)
	if user.ID == 0 {
		return ERROR_USERNAME_NOT_EXIST //用户不存在
	}
	if ScryptPw(password) != user.Password {
		//fmt.Printf("ScryptPw:%s,Password:%s\n", ScryptPw(password), user.Password)
		return ERROR_PASSWORD_WRONG //密码错误
	}
	if user.Role != 1 { //是否管理员
		return ERROR_USER_NO_RIGHT //无权限
	}
	return SUCCSE
}

// 根据用户名获取
func GetUser(username string) (UserManger, error) {
	var user UserManger
	err := DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return user, err
	}
	return user, err
}
