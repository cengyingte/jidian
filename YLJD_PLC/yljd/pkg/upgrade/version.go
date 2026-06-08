package upgrade

import (
	"yljd/models"
)

func getlocalVersion() string {
	var versionInfo models.VersionInfo
	versionInfo.Read()
	return versionInfo.Software
}
