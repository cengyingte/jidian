package protocol

const (
	On_flow_report = "/index/hook/on_flow_report" //播放器或推流器使用流量事件，置空则关闭

	On_http_access = "/index/hook/on_http_access" //访问http文件鉴权事件，置空则关闭鉴权

	On_play = "/index/hook/on_play" //播放鉴权事件，置空则关闭鉴权

	On_publish = "/index/hook/on_publish" //推流鉴权事件，置空则关闭鉴权

	On_record_mp4 = "/index/hook/on_record_mp4" //录制mp4切片完成事件

	On_record_ts = "/index/hook/on_record_ts" //录制 hls ts 切片完成事件

	On_rtsp_auth = "/index/hook/on_rtsp_auth" //rtsp播放鉴权事件，此事件中比对rtsp的用户名密码

	On_rtsp_realm = "/index/hook/on_rtsp_realm" //rtsp播放是否开启专属鉴权事件，置空则关闭rtsp鉴权。rtsp播放鉴权还支持url方式鉴权

	On_shell_login = "/index/hook/on_shell_login" //远程telnet调试鉴权事件

	On_stream_changed = "/index/hook/on_stream_changed" //直播流注册或注销事件

	On_stream_none_reader = "/index/hook/on_stream_none_reader" //无人观看流事件，通过该事件，可以选择是否关闭无人观看的流。配合general.streamNoneReaderDelayMS选项一起使用

	On_stream_not_found = "/index/hook/on_stream_not_found" //播放时，未找到流事件，通过配合hook.on_stream_none_reader事件可以完成按需拉流

	On_server_started = "/index/hook/on_server_started" //服务器启动报告，可以用于服务器的崩溃重启事件监听

	On_server_keepalive = "/index/hook/on_server_keepalive" //server保活上报
)

// type MediaInfo struct {
// 	MediaServer bool

// 	// 媒体服务器接流地址
// 	MediaServerIP net.IP

// 	// 媒体服务器接流端口
// 	MediaServerRtpPort int
// }

// var MediaI MediaInfo
