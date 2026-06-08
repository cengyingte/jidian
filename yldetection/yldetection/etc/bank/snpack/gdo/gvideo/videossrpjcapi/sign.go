package videossrpjcapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// GetAccessToken 获取访问令牌
func GetAccessToken(apiUrl, clientId, secret string) (string, error) {
	// 构建请求参数
	params := url.Values{}
	params.Add("clientId", clientId)
	params.Add("secret", secret)

	// 发送HTTP请求
	resp, err := http.Get(fmt.Sprintf("%s?%s", apiUrl, params.Encode()))
	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 解析响应
	var result struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	if result.Code != 0 {
		return "", fmt.Errorf("API错误: %s", result.Msg)
	}

	return result.Data.AccessToken, nil
}
