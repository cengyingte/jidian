package utilstool

import (
	"time"

	"github.com/gogf/gf/os/gproc"
)

func GetExpendTime(startTime time.Time) int64 {
	return int64(time.Since(startTime) / 1000000)
}

// 设置系统时间
func SetSystemTime(dateTime string) {
	gproc.ShellExec(`date -s  "` + dateTime + `"`)
	gproc.ShellExec(`hwclock -w`)
}

// 获取并设置系统时间
func GetSetSystem(url string, change int) (string, bool) {
	ntpUrl := "ntp.aliyun.com"
	if url != "" {
		ntpUrl = url
	}
	ntpTime, err := Time(ntpUrl)
	if err == nil {
		ntpTimeStr := ntpTime.Add(time.Duration(change) * time.Hour).Format(time.DateTime)
		return ntpTimeStr, true
	}
	return "", false
}
