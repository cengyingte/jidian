package upCamera

import (
	"yldetection/models"

	"gitee.com/wulalade/hwpack/onvif"
	"gitee.com/wulalade/hwpack/utils"
)

// xaddr更新
func XaddrOnvifUpdata() {
	cameras, err := models.GetAllCamera(false)
	if err != nil {
		return
	}
	devices, err := onvif.GetAllOnVifDevice()
	if err != nil {
		return
	}
	//xaddr更新
	for _, camera := range cameras {
		for _, device := range devices {
			if utils.GetIpFormXaddr(device.XAddr) == camera.Ip {
				if device.XAddr != "" && device.XAddr != camera.Xaddr {
					camera.UpCameraPara("xaddr", device.XAddr)
				}
				break
			}
		}
	}

}
