package upCamera

import (
	"yldetection/models"
	"yldetection/work/task"

	"gitee.com/wulalade/hwpack/onvif"
	"gitee.com/wulalade/hwpack/utils"
)

func All_UP() {
	cameras, err := models.GetAllCamera(false)
	if err != nil {
		return
	}
	// fmt.Println("cameras : ", cameras)
	devices, err := onvif.GetAllOnVifDevice()
	if err != nil {
		return
	}
	// fmt.Println("devices : ", devices)
	//xaddr更新
	for _, camera := range cameras {
		for _, device := range devices {
			if utils.GetIpFormXaddr(device.XAddr) == camera.Ip {
				if device.XAddr != "" && device.XAddr != camera.Xaddr {
					camera.UpCameraPara("xaddr", device.XAddr)
					camera.Xaddr = device.XAddr
					ok := cameraAutoGetURL(&camera)
					if ok {
						task.UpMange(camera.ID)
					}
				}
				break
			}
		}
	}
}
