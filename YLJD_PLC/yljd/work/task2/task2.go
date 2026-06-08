package task2

import (
	"time"
	"yljd/internal/modedef"
	"yljd/models"
	"yljd/pkg/logtool"
)

func Run() {
	nodes, err := models.GetAllNode(false)
	if err != nil {
		logtool.Handler.Info("GetAllNode : %+v", err)
	} else {
		for i := 0; i < len(nodes); i++ {
			// switch nodes[i].FormIndex {
			// case modedef.FormIndex_FENGJI:
			// 	//风机
			// 	modedef.FengJiTask(nodes[i].NodeUserdata)
			// }
			logtool.Handler.Info("NodeUserdata[%s] : %+v", nodes[i].NodeUserdata, nodes[i].Enable)
			if nodes[i].NodeUserdata != "" && nodes[i].Enable {
				go modedef.Task(nodes[i].NodeUserdata)
				time.Sleep(time.Millisecond * 200)
			}
		}
	}
}
