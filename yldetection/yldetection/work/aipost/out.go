package aipost

import (
	"time"
	"yldetection/models/mmmm"
	"yldetection/user/globe"
)

type handlerT struct {
	Imei string //唯一标志
}

var handler handlerT

func Run() {

	handler.Imei = globe.GetImei()

	go task()
}

func task() {
	aiPosts, err := mmmm.GetAiPostAll()
	if err != nil {
		return
	}

	for i := 0; i < len(aiPosts); i++ {
		if aiPosts[i].PostType == "" {
			if aiPosts[i].Code == "gd" {
				go posttask_gd(aiPosts[i].ID)
			} else if aiPosts[i].Code == "big" {
				go posttask_big(aiPosts[i].ID)
			} else if aiPosts[i].Code == "event" {
				go posttask_event(aiPosts[i].ID)
			} else {
				//post流程
				go posttask(aiPosts[i].ID)
			}

			time.Sleep(time.Second)
		}
	}
}
