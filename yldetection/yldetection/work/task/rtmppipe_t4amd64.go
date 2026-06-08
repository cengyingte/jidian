//go:build t4amd64 || a100amd64

package task

import (
	"fmt"
	"snpack/gdo/gvideo"
	"snpack/gdo/gvideo/videonormal"
	"strings"
	"yldetection/models"
	"yldetection/models/mmmm"
)

func esdk_NewVideo(url string) gvideo.Gvideo {
	return videonormal.NewVideo(url, nil)
}

func creat_pipe(serverip string, id int, aiModelLabelParaWithStream *mmmm.AiModelLabelParaWithStream) string {
	if serverip == "" {
		serverip = "localhost"
		// serverip = "127.0.0.1"
	}
	capParams := []string{}
	if aiModelLabelParaWithStream.Stream_1 && aiModelLabelParaWithStream.Stream_2 {
		capParams = []string{
			"appsrc",
			"! video/x-raw, format=BGR",
			"! videoconvert",
			"! video/x-raw, format=RGBA",
			"! tee name=srctee", //分流
			"srctee. ! queue",   //取流1
			"! videoconvert",
			fmt.Sprintf("! nvh264enc rc-mode=1 zerolatency=true bitrate=%d", models.Main_biterate),
			"! h264parse",
			"! flvmux",
			fmt.Sprintf("! rtmpsink location=rtmp://%s/live/%s", serverip, fmt.Sprintf("%d01", id)),
			"srctee. ! queue", //取流2
			"! videoscale",
			// "! video/x-raw,width=1280,height=720",
			"! video/x-raw,width=704,height=576",
			"! videoconvert",
			fmt.Sprintf("! nvh264enc rc-mode=1 zerolatency=true bitrate=%d", models.Sub_biterate),
			"! h264parse",
			"! flvmux",
			fmt.Sprintf("! rtmpsink location=rtmp://%s/live/%s", serverip, fmt.Sprintf("%d02", id)),
		}
	} else if aiModelLabelParaWithStream.Stream_1 {
		capParams = []string{
			"appsrc",
			"! video/x-raw, format=BGR",
			"! videoconvert",
			"! video/x-raw, format=RGBA",
			"! queue", //取流1
			"! videoconvert",
			fmt.Sprintf("! nvh264enc rc-mode=1 zerolatency=true bitrate=%d", models.Main_biterate),
			"! h264parse",
			"! flvmux",
			fmt.Sprintf("! rtmpsink location=rtmp://%s/live/%s", serverip, fmt.Sprintf("%d01", id)),
		}
	} else if aiModelLabelParaWithStream.Stream_2 {
		capParams = []string{
			"appsrc",
			"! video/x-raw, format=BGR",
			"! videoconvert",
			"! video/x-raw, format=RGBA",
			"! queue", //取流2
			"! videoscale",
			"! video/x-raw,width=704,height=576",
			"! videoconvert",
			fmt.Sprintf("! nvh264enc rc-mode=1 zerolatency=true bitrate=%d", models.Sub_biterate),
			"! h264parse",
			"! flvmux",
			fmt.Sprintf("! rtmpsink location=rtmp://%s/live/%s", serverip, fmt.Sprintf("%d02", id)),
		}
	}

	return strings.Join(capParams, " ")
}

func creat_pipe_esdk_source(serverip string, id int, aiModelLabelParaWithStream *mmmm.AiModelLabelParaWithStream) string {
	if serverip == "" {
		serverip = "localhost"
		// serverip = "127.0.0.1"
	}
	capParams := []string{}
	if aiModelLabelParaWithStream.Stream_3 && aiModelLabelParaWithStream.Stream_4 {
		capParams = []string{
			"appsrc",
			"! video/x-raw, format=BGR",
			"! videoconvert",
			"! video/x-raw, format=RGBA",
			"! tee name=srctee", //分流
			"srctee. ! queue",   //取流1
			"! videoconvert",
			fmt.Sprintf("! nvh264enc rc-mode=1 zerolatency=true bitrate=%d", models.Main_biterate),
			"! h264parse",
			"! flvmux",
			fmt.Sprintf("! rtmpsink location=rtmp://%s/live/%s", serverip, fmt.Sprintf("%d03", id)),
			"srctee. ! queue", //取流2
			"! videoscale",
			// "! video/x-raw,width=1280,height=720",
			"! video/x-raw,width=704,height=576",
			"! videoconvert",
			fmt.Sprintf("! nvh264enc rc-mode=1 zerolatency=true bitrate=%d", models.Sub_biterate),
			"! h264parse",
			"! flvmux",
			fmt.Sprintf("! rtmpsink location=rtmp://%s/live/%s", serverip, fmt.Sprintf("%d04", id)),
		}
	} else if aiModelLabelParaWithStream.Stream_3 {
		capParams = []string{
			"appsrc",
			"! video/x-raw, format=BGR",
			"! videoconvert",
			"! video/x-raw, format=RGBA",
			"! queue", //取流1
			"! videoconvert",
			fmt.Sprintf("! nvh264enc rc-mode=1 zerolatency=true bitrate=%d", models.Main_biterate),
			"! h264parse",
			"! flvmux",
			fmt.Sprintf("! rtmpsink location=rtmp://%s/live/%s", serverip, fmt.Sprintf("%d03", id)),
		}
	} else if aiModelLabelParaWithStream.Stream_4 {
		capParams = []string{
			"appsrc",
			"! video/x-raw, format=BGR",
			"! videoconvert",
			"! video/x-raw, format=RGBA",
			"! queue", //取流2
			"! videoscale",
			"! video/x-raw,width=704,height=576",
			"! videoconvert",
			fmt.Sprintf("! nvh264enc rc-mode=1 zerolatency=true bitrate=%d", models.Sub_biterate),
			"! h264parse",
			"! flvmux",
			fmt.Sprintf("! rtmpsink location=rtmp://%s/live/%s", serverip, fmt.Sprintf("%d04", id)),
		}
	}

	return strings.Join(capParams, " ")
}
