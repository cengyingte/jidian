package autoupload

import (
	"fmt"
	"os/exec"
	"yldetection/models"
	"yldetection/work/autogetversion"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
)

func AutoDo(url string, versionInfo models.VersionInfo) error {

	err, firmwareVersion := autogetversion.GetNewVersion(
		url,
		versionInfo.AppName,
		"linux",
		versionInfo.Hardware,
		"",
	)
	if err != nil {
		loglog.Handler.Warn("err : %v", err)
		return err
	}
	if firmwareVersion.FileURL == "" {
		loglog.Handler.Warn("FileURL 为空")
		return err
	}
	if autogetversion.CompareVersion(versionInfo.Software, firmwareVersion.Version) {
		err = autogetversion.DownNewVersion(firmwareVersion.FileURL, utils.GetWorkPath()+"/etc/shell/", firmwareVersion.FileName)
		if err != nil {
			loglog.Handler.Info("%s DownNewVersion err %v", firmwareVersion.FileURL, err)
			return err
		}
		//执行安装脚本
		loglog.Handler.Info("%s upto %s, err %v", versionInfo.Software, firmwareVersion.Version, err)
		// exe := exec.Command(utils.GetWorkPath() + "/etc/shell/" + "upload.sh")
		// err = exe.Start()
		exepara := utils.GetWorkPath() + "/etc/shell/" + "upload.sh"
		// exe := exec.Command("nohup", exepara, "> /dev/null", "2>&1", "&")
		// exe := exec.Command("nohup", exepara, ">", "/dev/null", "2>&1", "&")
		// exe := exec.Command(exepara, "> /dev/null", "2>&1", "&")
		// exe := exec.Command(exepara, ">", "/dev/null", "2>&1", "&")
		exe := exec.Command("nohup", exepara, ">", "/dev/null", "2>&1", "&")
		err = exe.Start()
		loglog.Handler.Info("%s upto %s, exepara %s run %s ,end err %v", versionInfo.Software, firmwareVersion.Version, exepara, utils.GetWorkPath()+"/etc/shell/"+firmwareVersion.FileName, err)
		return err
	} else {
		loglog.Handler.Info("%s >= %s,不需要更新", versionInfo.Software, firmwareVersion.Version)
		return fmt.Errorf("%s >= %s,不需要更新", versionInfo.Software, firmwareVersion.Version)
	}
	return nil
}
