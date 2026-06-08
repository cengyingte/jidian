package sensor

import (
	"yljd/models"
	"yljd/work/task"
)

func Run() {
	devices, err := models.GetAllDevice(true)
	// devices, err := models.GetAllDevice(true, false)
	if err != nil {
		return
	}
	for _, device := range devices {
		t := task.TaskInfo{Device: device}
		go t.CreatTask()
	}
}
