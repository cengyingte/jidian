package models

type VersionInfo struct {
	Software string `json:"software"`
	Hardware string `json:"hardware"`
	AppName  string `json:"appname"`
}

const (
	version_setction = "version_setction"
)
const (
	version_software_key = "version_software_key"
	version_hardware_key = "version_hardware_key"
	version_appname_key  = "version_appname_key"
)

// const (
// 	default_version_software = "00.00.15"
// 	default_version_hardware = "00.00.01"
// )

func (v *VersionInfo) Read() {
	v.Software = ReadTable(version_setction, version_software_key)
	v.Hardware = ReadTable(version_setction, version_hardware_key)
	v.AppName = ReadTable(version_setction, version_appname_key)
}
func (v *VersionInfo) Change() {
	flag := false
	last_versionInfo := VersionInfo{}
	last_versionInfo.Read()

	if last_versionInfo.Software != v.Software {
		WriteTable(version_setction, version_software_key, v.Software)
		flag = true
	}
	if last_versionInfo.Hardware != v.Hardware {
		WriteTable(version_setction, version_hardware_key, v.Hardware)
		flag = true
	}
	if last_versionInfo.AppName != v.AppName {
		WriteTable(version_setction, version_appname_key, v.AppName)
		flag = true
	}
	if flag {
		SaveTableToFile()
	}
}

// func addDefaultVersion() {
// 	versionInfo := VersionInfo{}
// 	versionInfo.Read()
// 	if versionInfo.Hardware != default_version_hardware || versionInfo.Software != default_version_software {
// 		versionInfo.Hardware = default_version_hardware
// 		versionInfo.Software = default_version_software
// 		versionInfo.Change()
// 	}

// 	logtool.Handler.Info("version %+v", versionInfo)
// }
