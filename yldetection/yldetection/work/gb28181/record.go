package gb28181

import (
	"time"
	"yldetection/models"

	"github.com/wulalawulala/g28181/device"
)

func readFile(file string, mrsp *device.MessageRecordInfoRspV2, mreq *device.MessageRecordInfoReceive, push_index string) {

	mrsp.CmdType = mreq.CmdType
	mrsp.SN = mreq.SN
	mrsp.DeviceID = mreq.DeviceID

	s, _ := time.ParseInLocation("2006-01-02T15:04:05", mreq.StartTime, time.Local)
	e, _ := time.ParseInLocation("2006-01-02T15:04:05", mreq.EndTime, time.Local)

	records, total := models.ListRecords(push_index, s.Format("2006-01-02 15:04:05"), e.Format("2006-01-02 15:04:05"))
	mrsp.SumNum = int(total)
	for _, v := range records {
		var item device.RecordItem
		item.DeviceID = mrsp.DeviceID
		item.Name = "yl_dlsb_camera"
		item.FilePath = v.FileName
		start := time.Unix(v.StartTime, 0)
		item.StartTime = start.Format("2006-01-02T15:04:05")
		item.EndTime = start.Add(time.Duration(v.TimeLen) * time.Second).Format("2006-01-02T15:04:05")
		item.Secrecy = 0
		mrsp.Item = append(mrsp.Item, item)
		// mrsp.Records.Item = append(mrsp.Records.Item, item)
	}
	// mrsp.Records.Num = int(total)
}
