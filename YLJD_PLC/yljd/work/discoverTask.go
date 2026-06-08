package work

import (
	"yljd/models"
	"yljd/pkg/find"

	"github.com/astaxie/beego"
)

func findTask() {
	u := models.DeviceInfo{}
	u.Read()
	//设置项目名称
	find.SetDeviceName(u.Name)

	var versionInfo models.VersionInfo
	versionInfo.Read()
	//设置硬件版本号
	find.SetHwVersion(versionInfo.Hardware)
	//设置软件版本号
	find.SetFwVersion(versionInfo.Software)

	if portI, err := beego.AppConfig.Int("httpport"); err == nil {
		//设置端口号
		find.SetPort(uint16(portI))
	}

	lanInfo := models.LanInfo{}
	lanInfo.Read()
	//子网掩码
	find.SetMask(lanInfo.Mask)
	//设置网关
	find.SetGateway(lanInfo.Gateway)

	interName := beego.AppConfig.String("discoveryName")
	if interName == "" {
		interName = "eth0"
	}
	go find.Run(interName, true)
}
