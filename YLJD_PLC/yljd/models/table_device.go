package models

type DeviceInfo struct {
	Name     string `json:"name"`
	Describe string `json:"describe"` //详细描述信息

	Group  string `json:"group"`  //集群号
	ParkNo string `json:"parkNo"` //园区编号
	Imei   string `json:"imei"`   //设备编号(唯一值)

	FirstFlag bool `json:"firstflag"`
}

const (
	device_section = "device_section"
)

const (
	device_group_key    = "device_group_key"
	device_parkNo_key   = "device_parkNo_key"
	device_imei_key     = "device_imei_key"
	device_describe_key = "device_describe_key"

	device_name_key      = "device_name_key"
	device_firstflag_key = "device_firstflag_key"
)
const (
	default_device_group    = "0"
	default_device_parkNo   = "00"
	default_device_imei     = "xmrbi00000001"
	default_device_describe = "yljd-gateway"

	default_device_name      = "YL-JD"
	default_device_firstflag = false
)

func (d *DeviceInfo) Read() {
	d.Group = ReadTable(device_section, device_group_key)
	d.ParkNo = ReadTable(device_section, device_parkNo_key)
	d.Imei = ReadTable(device_section, device_imei_key)
	d.Describe = ReadTable(device_section, device_describe_key)

	d.Name = ReadTable(device_section, device_name_key)
	d.FirstFlag = hashValueToBool(ReadTable(device_section, device_firstflag_key))
}
func (d *DeviceInfo) Change(force bool) {
	flag := false
	last_deviceInfo := DeviceInfo{}
	last_deviceInfo.Read()

	if last_deviceInfo.Group != d.Group {
		WriteTable(device_section, device_group_key, d.Group)
		flag = true
	}
	if last_deviceInfo.ParkNo != d.ParkNo {
		WriteTable(device_section, device_parkNo_key, d.ParkNo)
		flag = true
	}
	if last_deviceInfo.Imei != d.Imei {
		WriteTable(device_section, device_imei_key, d.Imei)
		flag = true
	}

	if force {
		if last_deviceInfo.Describe != d.Describe {
			WriteTable(device_section, device_describe_key, d.Describe)
			flag = true
		}
		if last_deviceInfo.Name != d.Name {
			WriteTable(device_section, device_name_key, d.Name)
			flag = true
		}

		if last_deviceInfo.FirstFlag != d.FirstFlag {
			WriteTable(device_section, device_firstflag_key, boolToHashValue(d.FirstFlag))
			flag = true
		}
	}

	if flag {
		SaveTableToFile()
	}
}
func addDefaultDevice() {
	deviceInfo := DeviceInfo{
		Group:    default_device_group,
		ParkNo:   default_device_parkNo,
		Imei:     default_device_imei,
		Describe: default_device_describe,

		Name:      default_device_name,
		FirstFlag: default_device_firstflag,
	}
	deviceInfo.Change(true)
}
