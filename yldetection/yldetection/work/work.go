package work

import (
	//_ "yldetection/work/addString"
	"io"
	"os"
	"time"
	"yldetection/internal/hmq"
	"yldetection/models"
	"yldetection/user/globe"
	"yldetection/work/aipost"
	"yldetection/work/disk"
	"yldetection/work/find"
	"yldetection/work/gb28181"
	"yldetection/work/gps"
	"yldetection/work/modelupload"
	"yldetection/work/task"
	"yldetection/work/uplatform"

	"gitee.com/wulalade/hwpack/loglog"
)

// 文件拷贝
func Filecopy(src, dstPath, dstName string) (int64, error) {

	source, err := os.Open(src)
	if err != nil {
		//fmt.Println("copy open is err", err)
		return 0, err
	}
	defer source.Close()

	if _, err := os.Stat(dstPath); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(dstPath, os.ModePerm)
	}

	destination, err := os.Create(dstName)

	if err != nil {
		//fmt.Println("copy Create is err", err)
		return 0, err
	}
	defer destination.Close()
	nBytes, err := io.Copy(destination, source)
	return nBytes, err
}

func init() {

	var platInfo models.PlatInfo
	platInfo.Read()
	globe.SetPlatInfos(platInfo)

}

func Web_version(software string, hardware string, appname string) int {
	var v models.VersionInfo
	v.Software = software
	v.Hardware = hardware
	v.AppName = appname
	v.Change()
	loglog.Handler.Info("version %+v", v)
	return 0
}
func Init(AppVersion, AppPlatform, DES, AppName string) {
	Web_version(AppVersion, DES, AppName)
	modelupload.SetDevicePlatform(DES)
}

func Work() {
	// absPath := utils.GetWorkPath() + "/etc/tmp/"
	// if _, err := os.Stat(absPath + "private_key"); os.IsNotExist(err) {
	// 	Filecopy(absPath+"private_key", "/tmp", "/tmp/private_key")
	// }

	// if _, err := os.Stat(absPath + "pub_key"); os.IsNotExist(err) {
	// 	Filecopy(absPath+"pub_key", "/tmp", "/tmp/pub_key")
	// }
	go gps.Run()

	time.Sleep(time.Second * 2)

	//启动线程
	go task.Run()

	//设备发现,被发现功能
	go find.Run()

	//摄像头发现功能
	// go upCamera.Run()

	//删除多余的数据库
	go disk.Run()

	go gb28181.Run()

	go aipost.Run()

	go hmq.Run()

	go uplatform.Run()

	go modelupload.Run()
}
