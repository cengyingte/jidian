package models

import (
	"strconv"

	"gorm.io/gorm"
)

type Area struct {
	// 表字段
	gorm.Model
	Enable bool //是否启用

	//设置的参数
	AreaNum  uint   //逻辑编号
	AreaName string //区域名字

	//led控制模式
	LedNum uint //对应的led灯的编号，在1外置灯模式下才有用

	//坐标点
	AX uint //点的坐标
	AY uint
	BX uint
	BY uint
	CX uint
	CY uint
	DX uint
	DY uint

	UserID uint     `gorm:"index:user_id"`                               //对应ipCamer的id
	Result []Result `gorm:"FOREIGNKEY:AreaID;ASSOCIATION_FOREIGNKEY:ID"` //识别结果

}

func addDefaultArea() {

	if !DB.Migrator().HasTable(&Area{}) {
		DB.Migrator().CreateTable(&Area{})
		for i := 0; i < MaxCamera; i++ {
			for j := 0; j < MaxArea; j++ {
				area := Area{
					Enable:   false,
					AreaNum:  uint(j),
					AreaName: "area_" + strconv.Itoa(j+1),
					LedNum:   uint(j),
					//AX:,
					UserID: uint(i + 1),
				}
				area.Create()
			}
		}

	}
	DB.AutoMigrate(&Area{})
}

//新建
func (area *Area) Create() (uint, error) {

	if err := DB.Create(area).Error; err != nil {
		return 0, err
	}
	return area.ID, nil
}

func GetAreasByIdOne(id uint) *Area {
	area := &Area{}
	DB.Find(area, id)

	return area
}

//根据user_id读取所有信息
func GetAreasByUserIdAndAreaName(user_id uint, areaName string) (Area, error) {
	var area Area
	err := DB.Where("user_id = ? and area_name = ?", user_id, areaName).First(&area).Error

	return area, err
}

//根据user_id读取所有信息
func GetAreasByUserIdAndAreaNum(user_id uint, areaNum uint) (Area, error) {
	var area Area
	var err error
	err = DB.Where("user_id = ? and area_num = ?", user_id, areaNum).First(&area).Error

	return area, err
}

//根据user_id读取所有信息
func GetAreasByUserId(user_id uint) []Area {
	var areas []Area
	if user_id == 0 {
		DB.Find(&areas)
	} else {
		DB.Where("user_id = ?", user_id).Find(&areas)
	}
	return areas
}

//更新UpAreaPara的数据 (单个数据)
func (area *Area) UpAreaPara(para string, status interface{}) error {
	return DB.Model(&area).Update(para, status).Error
}

//更新UpAreaParas的数据 (多个数据)
func (area *Area) UpAreaParas(paras map[string]interface{}) error {
	return DB.Model(&area).Updates(paras).Error
}

//升级点的信息
func (area *Area) UpAreaPoints(Ax, Ay, Bx, By, Cx, Cy, Dx, Dy uint) error {
	return DB.Model(&area).Updates(map[string]interface{}{
		"ax": Ax,
		"ay": Ay,
		"bx": Bx,
		"by": By,
		"cx": Cx,
		"cy": Cy,
		"dx": Dx,
		"dy": Dy,
	}).Error

}
