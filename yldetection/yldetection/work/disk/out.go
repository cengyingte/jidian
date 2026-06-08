package disk

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
	"github.com/gogf/gf/os/gcron"
)

var path string
var maxcache float32

func Run() {
	var jInfo models.JpgeInfo
	jInfo.Read()
	path = jInfo.File
	if path == "" {
		path = fmt.Sprintf(utils.GetWorkPath() + "/etc/image/save")
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		os.MkdirAll(path, 0x666)
	}
	maxcache = float32(jInfo.Maxcache)

	loglog.Handler.Info("delete database %s", path)
	//凌晨的时候执行任务
	// gcron.AddSingleton("0 0 3 * * *", func() {
	gcron.AddSingleton("0 50 23 * * *", func() {
		// datastring := path + time.Now().AddDate(0, 0, -120).Format("20060102")
		// os.RemoveAll(datastring)
		// loglog.Handler.Info("delete database : %s", datastring)
		// deleteOvertimeDb(120)
		// deleteOvertimeDb(360)
		// deleteOvertimeDb(360 * 3)
		//重启。没有理由
		os.Exit(0)
	})
	// gcron.AddSingleton("0 */3 * * * ?", func() {
	gcron.AddSingleton("0 */1 * * * ?", func() {
		// gcron.AddSingleton("0 */1 * * * ?", func() {
		// fmt.Println("每5分钟运行一次", time.Now())
		// 去删除过多的图片数据
		if path != "" {
			used, err := GetPathDiskUsed(path)
			if err == nil && float32(used) > (0.6*maxcache) {
				// if float32(used) > (0.9 * maxcache) {
				// 	err = RemovePathUsed(path, 4)
				// } else if float32(used) > (0.8 * maxcache) {
				// 	err = RemovePathUsed(path, 3)
				// } else if float32(used) > (0.7 * maxcache) {
				// 	err = RemovePathUsed(path, 2)
				// } else {
				err = RemovePathUsed(path, 1)
				// }
				// fmt.Println("每1分钟运行一次 ", time.Now(), "!!!!", err)
				// loglog.Handler.Info("每5分钟运行一次(%v) (使用%d): %v", time.Now(), used, err)
			}
			loglog.Handler.Info("每1min运行一次(%v) (使用%d): %v", time.Now(), used, err)
		}
		// loglog.Handler.Info("每1分钟运行一次")
	})
	//select {}

	gcron.AddSingleton("0 50 2 * * *", func() {
		rm_models()
	})
}

const db_max = 16

func rm_models() {
	used, err := GetPathDiskUsed("/home/xmrbi/data/yldetection/etc/bank/mubiao")
	if err == nil && float32(used) > (1024*5) {
		num := 0
		for {
			num++
			aishowlists, aishowlists_all := mmmm.ListAiShows("", "", "", num, db_max, "", "", "")
			//loglog.Handler.Info("111 111 mubiao %+v", aishowlists)
			for i := 0; i < len(aishowlists); i++ {
				num2 := 0
				for {
					num2++
					aimodels, aimodels_all := mmmm.ListAimodelsNolike2("", aishowlists[i].Code, string(mmmm.BASETYPE_MODEL), num2, db_max, "", "", "", "", "")
					//loglog.Handler.Info("111 222 code %s mubiao %+v", aishowlists[i].Code, aimodels)
					aimodels_len := 0
					if int(aimodels_all) >= num2*db_max+2 {
						//还有剩余
						aimodels_len = len(aimodels)
					} else {
						aimodels_len = len(aimodels) - 2
					}
					if aimodels_len <= 0 {
						continue
					}
					sort.Slice(aimodels, func(i, j int) bool {
						return aimodels[i].ID < aimodels[j].ID
					})
					for j := 0; j < (aimodels_len); j++ {
						arry := strings.Split(aimodels[j].Path, "/")
						if len(arry) > 9 {
							modelspath := strings.Join(arry[:len(arry)-1], "/")
							loglog.Handler.Info("RemoveAll code %s models %s", aishowlists[i].Code, modelspath)
							os.RemoveAll(modelspath)
						}
					}
					if num2*db_max >= int(aimodels_all) {
						break
					}
				}
			}
			if num*db_max >= int(aishowlists_all) {
				break
			}
		}
	}
	loglog.Handler.Info("mubiao 每0250运行一次(%v) (使用%d): %v", time.Now(), used, err)
}
