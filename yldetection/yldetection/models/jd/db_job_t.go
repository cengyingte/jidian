package jd

import "gorm.io/gorm"

//任务表
type JobTable struct {

	// 表字段
	gorm.Model

	Enable bool //是否启用

	Name   string //命名
	Func   string //调用的函数
	Cron   string `gorm:"type:varchar(100)" json:"cron"` //定时器
	Status string //状态

	DeviceUserdata   string //主设备
	NodeUserdata     string `gorm:"index:node_userdata"`     //所属设备
	RegisterUserdata string `gorm:"index:register_userdata"` //所属寄存器
	Exceptvalue      string //值

	Mode ModeString //0: 直接操作值  99:定时器 100:定时器时间同步
}
type ModeString string

const (
	AutoSyncTime_ModeString ModeString = "AutoSyncTime_ModeString"
)

// 新建
func (job *JobTable) Create(db *gorm.DB) (uint, error) {
	if err := db.Create(job).Error; err != nil {
		return 0, err
	}
	return job.ID, nil
}

// 删除
func (job *JobTable) Delete(db *gorm.DB) (uint, error) {
	err := db.Where("id = ?", job.ID).Unscoped().Delete(&JobTable{}).Error
	return job.ID, err
}

// 更新UpJobPara的数据 (单个数据)
func (job *JobTable) UpJobPara(db *gorm.DB, para string, status interface{}) error {
	return db.Model(&job).Update(para, status).Error
}

// 更新UpJobParas的数据 (多个数据)
func (job *JobTable) UpJobParas(db *gorm.DB, paras map[string]interface{}) error {
	return db.Model(&job).Updates(paras).Error
}

// 根据id获取设备下面的信息
func GetJobById(db *gorm.DB, id uint) (JobTable, error) {
	var job JobTable
	result := db.First(&job, id)
	return job, result.Error
}

func GetAllJobTableWithMode(db *gorm.DB, mode ModeString) ([]JobTable, error) {
	var jobTables []JobTable
	result := db.Model(JobTable{}).Where("mode = ?", mode).Find(&jobTables)
	return jobTables, result.Error
}
