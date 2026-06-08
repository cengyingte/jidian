package manage

import (
	"sync"
	"yldetection/models"
	"yldetection/user/protocol"

	"gitee.com/wulalade/hwpack/lpr/aiApiT"
)

// 摄像头的字段
type MangeT struct {
	Camera        models.Camera               //复用地址
	Quad          [models.MaxArea]aiApiT.Quad //区域点信息
	ViewEvents    map[string]ViewEvent        //事件记录
	WriteFlag     bool                        //写入图片的标志位
	LastEvents    protocol.EventsInfo         //最后的信息
	Width, Height float64                     //图片的宽和高
}

type Handler struct {
	MangeTs sync.Map //储存所有节点的信息
}

var handler Handler

type VALUETYPE int

const (
	VALUETYPE_NONE   VALUETYPE = 0 //未设置
	VALUETYPE_STOP   VALUETYPE = 1 //stop命令
	VALUETYPE_RELOAD VALUETYPE = 2 //重启命令
	VALUETYPE_CMD    VALUETYPE = 3 //cmd命令
)
