package find

import (
	"yldetection/models"

	"gitee.com/wulalade/hwpack/discover"
	"gitee.com/wulalade/hwpack/utils"
	"github.com/astaxie/beego"
)

func Run() {

	//设置项目名称
	itemName := "检测系统"
	discover.SetDeviceName(itemName)
	//设置硬件版本号
	discover.SetHwVersion(models.HF_Version)
	//设置软件版本号
	discover.SetFwVersion(models.SF_Version)
	if portI, err := beego.AppConfig.Int("httpport"); err == nil {
		//设置端口号
		discover.SetPort(uint16(portI))
	}
	//读取数据信息
	w := models.WanInfo{}
	w.Read()
	//子网掩码
	discover.SetMask(w.Mask)
	//设置网关
	discover.SetGateway(w.Gateway)

	if utils.GetPlatformValue() == utils.Windows {
		discover.Run("WLAN", true)
		//discover.Run("")
	} else {
		discover.Run("eth0", true)
	}
}
