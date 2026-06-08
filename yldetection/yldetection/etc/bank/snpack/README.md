

g, err := gai.NewGai("rtspsrc location=rtsp://admin:xmrbi123@192.168.175.232:554/Streaming/Channels/101 latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink")


rtsp://192.168.1.11:48554/live/stream



nmcli device wifi hotspot ifname wlan0 con-name ylHostspot ssid yl_wrj_h password xmrbi3967968
nmcli connection modify ylHostspot connection.autoconnect yes

192.168.200.55

go build -tags t4amd64 -ldflags="-v -w -s"