package gutil

import (
	"fmt"
	"net/url"
	"strings"
)

func ParseHikAndSsrpjcURL(rawURL string) (appKey, secret, addr, cameraID, streamType string, err error) {
	// 解析 URL
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("failed to parse URL: %v", err)
	}

	// 提取认证信息（appKey:secret）
	if parsedURL.User == nil {
		return "", "", "", "", "", fmt.Errorf("URL must contain authentication (appKey:secret)")
	}
	appKey = parsedURL.User.Username()
	secret, _ = parsedURL.User.Password()

	// 提取 IP:Port
	scheme := parsedURL.Scheme // 获取原始协议（如 "rtsp", "https"）
	if scheme == "" {
		scheme = "https" // 默认协议（如果原始URL没有协议头）
	}
	addr = fmt.Sprintf("%s://%s", scheme, parsedURL.Host)

	// 提取路径部分（如 /camera1/main）
	pathParts := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")
	if len(pathParts) < 2 {
		return "", "", "", "", "", fmt.Errorf("URL path must be in format /camera_id/stream_type")
	}
	cameraID = pathParts[0]
	streamType = pathParts[1]
	if strings.Contains(streamType, "main") || strings.Contains(streamType, "101") {
		streamType = "0"
	} else if strings.Contains(streamType, "sub") || strings.Contains(streamType, "102") {
		streamType = "1"
	} else if strings.Contains(streamType, "stream3") ||
		strings.Contains(streamType, "extra") ||
		strings.Contains(streamType, "third") || strings.Contains(streamType, "103") {
		streamType = "2"
	}

	return appKey, secret, addr, cameraID, streamType, nil
}
