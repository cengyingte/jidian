package pushFlow

import (
	"fmt"
	"os"
	"strings"
	"time"
	"yldetection/work/manage"

	"gitee.com/wulalade/hwpack/utils"
)

/*
	params := []string{
		"-stimeout",
		"2000000",
		"-rtsp_transport",
		"tcp",
		"-max_delay",
		"500000",
		"-i",
		StreamUrl,
		"-vcodec",
		"copy",
		"-acodec",
		"copy",
		"-f",
		"flv",
		fmt.Sprintf("rtmp://127.0.0.1:1935/live/stream%d", value.ID),
	}
	"/opt/ffmpeg/bin/ffmpeg"
	"/usr/bin/ffmpeg"
*/
//%s -re -i %s -c:a aac -strict -2 -ar 44100 -ab 48k -c:v libx264 -f flv %s
func startPush(user_id uint, h *PushFlowHandler) {
	value, ok := h.timeMap.Load(user_id)
	if ok {
		//更新时间
		pubCamera, ok := value.(pubCameraT)
		if ok {
			pubCamera.StartTime = time.Now()
			h.timeMap.Store(user_id, pubCamera)
		}
	} else {
		man, ok := manage.Get(user_id)
		if ok {
			params := []string{
				"-stimeout",
				"2000000",
				"-rtsp_transport",
				"tcp",
				"-max_delay",
				"500000",
				"-i",
				man.GetRtspUrl(),
				"-vcodec",
				"copy",
				"-acodec",
				"copy",
				"-f",
				"flv",
				fmt.Sprintf("rtmp://127.0.0.1:1935/live/stream%d", user_id),
			}
			// params := []string{
			// 	"-stimeout",
			// 	"2000000",
			// 	"-rtsp_transport",
			// 	"tcp",
			// 	"-max_delay",
			// 	"500000",
			// 	"-i",
			// 	man.GetRtspUrl(),
			// 	// "-c:a aac -strict -2 -ar 44100 -ab 48k",
			// 	"-c:a",
			// 	"aac",
			// 	"-strict",
			// 	"-2",
			// 	"-ar",
			// 	"44100",
			// 	"-ab",
			// 	"48k",
			// 	"-c:v",
			// 	"libx264",
			// 	"-f",
			// 	"flv",
			// 	fmt.Sprintf("rtmp://127.0.0.1:1935/live/stream%d", user_id),
			// }
			var ffmpegPath string
			if _, err := os.Stat("/opt/ffmpeg/bin/ffmpeg"); !os.IsNotExist(err) {
				ffmpegPath = "/opt/ffmpeg/bin/ffmpeg"
			} else if _, err := os.Stat("/opt/sophon/sophon-ffmpeg-latest/bin/ffmpeg"); !os.IsNotExist(err) {
				ffmpegPath = "/opt/sophon/sophon-ffmpeg-latest/bin/ffmpeg"
			} else {
				ffmpegPath = "/usr/bin/ffmpeg"
			}
			fmt.Println("test paras : ", strings.Join(params, " "))
			// p := h.gprocManger.NewProcess(ffmpegPath, params, os.Environ())
			//outInfo := bytes.Buffer{}
			//errInfo := bytes.Buffer{}
			p := h.gprocManger.NewProcess(ffmpegPath, params, []string{})
			p.Stdout = nil
			//p.Stdout = &outInfo
			p.Stdin = nil
			p.Stderr = nil
			//p.Stderr = &errInfo
			pid, err := p.Start()
			if err == nil {
				//成功
				var pubCamera pubCameraT
				pubCamera.StartTime = time.Now()
				pubCamera.Pid = pid
				pubCamera.rtspUrl = man.GetRtspUrl()
				h.timeMap.Store(user_id, pubCamera)
				//释放掉同步资源
				h.waitgroup.Done()
				fmt.Println("!!!!!!!!!!!!pub :", user_id)
				//等待程序结束
				err = p.Wait()

				fmt.Println("!!!!!!!!!!!!pub end:", user_id, " , ", err)
				//fmt.Println("!!!!!!!!!!!!pub end:", user_id, " , ", err, " , ", outInfo.String(), " , ", errInfo.String())
				h.timeMap.Delete(user_id)
				h.gprocManger.RemoveProcess(pid)
				return
			}
		}
	}
	h.waitgroup.Done()
}

// 推流检测
func (handler *PushFlowHandler) task() {
	handler.timeMap.Range(func(key, value interface{}) bool {
		if pubCamera, ok := value.(pubCameraT); ok {
			if utils.GetExpendTime(pubCamera.StartTime) > (10 * 1000) {
				process := handler.gprocManger.GetProcess(pubCamera.Pid)
				if process != nil {
					process.Kill()
				}
			}
		}
		return true
	})
}

// 推流进程
func pushFlowProcess(handler *PushFlowHandler) {
	idleDuration := 5 * time.Second
	idleDelay := time.NewTimer(idleDuration)
	defer idleDelay.Stop()

	for {
		select {
		case <-idleDelay.C:
			idleDelay.Reset(idleDuration)
			handler.task()
		case pub, ok := <-handler.Pub_ch:
			if ok {
				handler.waitgroup.Add(1)
				go startPush(pub.UserID, handler)
				handler.waitgroup.Wait()
			}
		}
	}
}

// 对外提供的接口
func ReqFlvPushFlow(req ControlPub) string {
	if handler.Pub_ch != nil && len(handler.Pub_ch) < 5 {
		handler.Pub_ch <- req
	}
	//http: //192.168.1.27:8080/live/stream.flv
	//return (fmt.Sprintf("http://192.168.254.1:18880/live?port=1935&app=live&stream=stream%d", userID))
	// return (fmt.Sprintf(handler.rtcUrl, handler.ip, 40080, req.UserID))
	// return (fmt.Sprintf(handler.rtcUrl, handler.ip, 40080, req.UserID))
	return (fmt.Sprintf(handler.rtcUrl2, req.UserID))
}
