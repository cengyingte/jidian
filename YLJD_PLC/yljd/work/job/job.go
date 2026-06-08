package job

import (
	"fmt"
	"time"
	"yljd/internal/noqM"
	"yljd/internal/protocol"
	"yljd/models"

	"github.com/gogf/gf/os/gcron"
)

// 0 30 */6 * * ?  6小时执行一次
func autoSyncTime(jobTable models.JobTable) {
	gcron.AddSingleton(jobTable.Cron, func() {
		nowtime := time.Now()
		regValue := fmt.Sprintf("%02d%02d%02d%02d%02d%02d", nowtime.Year()%2000, nowtime.Month(), nowtime.Day(), nowtime.Hour(), nowtime.Minute(), nowtime.Second())
		noqM.PubMsgStr(
			jobTable.DeviceUserdata,
			protocol.ControlInfos_t{
				Priority: -1,
				Count:    1,
				ControlInfos: []protocol.ControlInfo_t{
					{
						RegUserdata: jobTable.RegisterUserdata,
						Exceptvalue: regValue,
					},
				},
			})
	}, jobTable.Name)
}

func Run() {
	time.Sleep(time.Second * 30)

	jobTables, err := models.GetAllJobTableWithMode(models.AutoSyncTime_ModeString)
	if err == nil {
		for i := 0; i < len(jobTables); i++ {
			autoSyncTime(jobTables[i])
		}
	}

	// select {}
}
