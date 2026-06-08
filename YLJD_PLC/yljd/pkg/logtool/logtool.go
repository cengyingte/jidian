package logtool

import (
	"encoding/json"
	"yljd/pkg/utilstool"

	"github.com/astaxie/beego/logs"
)

var (
	Handler *logs.BeeLogger
)

const (
	LevelEmergency = iota
	LevelAlert
	LevelCritical
	LevelError
	LevelWarning
	LevelNotice
	LevelInformational
	LevelDebug
)

// beego 日志配置结构体
type LoggerConfig struct {
	FileName            string `json:"filename"`
	Level               int    `json:"level"`    // 日志保存的时候的级别，默认是 Trace 级别
	Maxlines            int    `json:"maxlines"` // 每个文件保存的最大行数，默认值 1000000
	Maxsize             int    `json:"maxsize"`  // 每个文件保存的最大尺寸，默认值是 1 << 28, //256 MB
	Daily               bool   `json:"daily"`    // 是否按照每天 logrotate，默认是 true
	Maxdays             int    `json:"maxdays"`  // 文件最多保存多少天，默认保存 7 天
	Rotate              bool   `json:"rotate"`   // 是否开启 logrotate，默认是 true
	Perm                string `json:"perm"`     // 日志文件权限
	RotatePerm          string `json:"rotateperm"`
	EnableFuncCallDepth bool   `json:"-"` // 输出文件名和行号
	LogFuncCallDepth    int    `json:"-"` // 函数调用层级
}

func init() {

	workPath := utilstool.GetAbsPath()
	//fmt.Println("work Path", workPath)
	log := logs.NewLogger()
	log.SetLevel(logs.LevelInformational) // 设置日志写入缓冲区的等级
	var logCfg = LoggerConfig{
		FileName: workPath + "/etc/logs/log.log",
		Maxlines: 10000000,
		Maxsize:  (1 << 20), //1m
		Level:    7,
		Maxdays:  3,
		// EnableFuncCallDepth: false,
		EnableFuncCallDepth: true,
		// LogFuncCallDepth:    3,
		LogFuncCallDepth: 2,
		RotatePerm:       "777",
		Perm:             "777",
		Rotate:           true,
		Daily:            true,
	}
	b, _ := json.Marshal(&logCfg)
	log.SetLogger("file", string(b))
	log.EnableFuncCallDepth(logCfg.EnableFuncCallDepth)
	log.SetLogFuncCallDepth(logCfg.LogFuncCallDepth)
	Handler = log

	Handler.Info("log init in %s/etc/logs/ successful", workPath)

}
