package upCamera

import (
	"yldetection/models"

	"gitee.com/wulalade/hwpack/onvif"
)

// 根据xaddr自动取获取更新新的数据
func cameraAutoGetURL(camera *models.Camera) bool {
	var up_flag bool = false
	if camera.Xaddr == "" {
		return up_flag
	}
	mediaServe, err := onvif.GetAssignDeviceServices("ver10/media", camera.Xaddr, camera.User, camera.Password)
	if err != nil {
		return up_flag
	}
	shapshot_url, err := onvif.GetShapshotUrl(string(mediaServe.XAddr), string(mediaServe.Namespace), camera.User, camera.Password)
	if err != nil {
		return up_flag
	}
	stream_url, err := onvif.GetStreamUrl(string(mediaServe.XAddr), string(mediaServe.Namespace), camera.User, camera.Password)
	if err != nil {
		return up_flag
	}
	read_shapshot_url := onvif.GetShapJPGEbyURL(shapshot_url, "//"+camera.User+":"+camera.Password+"@")
	if read_shapshot_url != "" && read_shapshot_url != camera.ShapshotUrl {
		camera.UpCameraPara("shapshot_url", read_shapshot_url)
		up_flag = true
	}
	read_stream_url := onvif.GetShapJPGEbyURL(stream_url, "//"+camera.User+":"+camera.Password+"@")
	if read_stream_url != "" && read_stream_url != camera.StreamUrl {
		camera.UpCameraPara("stream_url", read_stream_url)
		up_flag = true
	}

	return up_flag
}

// stream更新
func StreamOnvifUpdata() {
	cameras, err := models.GetAllCamera(false)
	if err != nil {
		return
	}
	//stream更新
	for _, camera := range cameras {
		cameraAutoGetURL(&camera)
	}

}
