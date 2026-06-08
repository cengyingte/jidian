package models

import "gorm.io/gorm"

//任务下发记录
type Task struct {
	gorm.Model

	AiSceneID      uint
	EventUnixMilli int64 //毫秒级时间戳

	TaskId string `json:"taskId"`
}

func addDefaultTask() {
	if !DB.Migrator().HasTable(&Task{}) {
		DB.Migrator().CreateTable(&Task{})
	}

	DB.AutoMigrate(&Task{})

}

// 新建
func (task *Task) Create() (uint, error) {
	if err := DB.Create(task).Error; err != nil {
		return 0, err
	}
	return task.ID, nil

}

func AddNewTask(AiSceneID uint, EventUnixMilli int64, TaskId string) {
	var task Task
	task.AiSceneID = AiSceneID
	task.EventUnixMilli = EventUnixMilli
	task.TaskId = TaskId
	task.Create()
}

func GetTask(AiSceneID uint, EventUnixMilli int64) (*Task, error) {
	task := &Task{}

	ret := DB.Where("ai_scene_id = ? and event_unix_milli <= ?", AiSceneID, EventUnixMilli).Last(task).Error

	return task, ret
}
