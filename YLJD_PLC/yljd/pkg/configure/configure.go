package configure

import (
	"yljd/models"
	"yljd/pkg/globe"
)

func Init() {
	var deviceInfo models.DeviceInfo
	deviceInfo.Read()
	globe.SetDeviceParas(deviceInfo.Group, deviceInfo.ParkNo, deviceInfo.Imei)

	var platform models.PlatfromInfo
	platform.Read()
	globe.SetMqttParas(platform.Url, deviceInfo.Imei, platform.User, platform.Pass)

}
