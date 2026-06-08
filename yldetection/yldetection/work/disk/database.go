package disk

import (
	"time"
	"yldetection/models"
)

const one_delete_size = 100

func deleteOvertimeDb(lastday int) {
	//得到几天的数据
	daybefor := time.Now().AddDate(0, 0, -lastday).Format("2006-01-02 15:04:05")
	counts := models.GetResultCount(daybefor)

	run_size := int(counts / one_delete_size)
	if counts%one_delete_size == 0 {
		run_size++
	}
	//删除数据库全部信息
	for i := 0; i < run_size; i++ {
		models.ResultsRemove(daybefor, one_delete_size)
		time.Sleep(time.Second * 5)
	}

}
