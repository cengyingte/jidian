package videohkoneapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

func ComputeHmac256(message string, secret string) string {
	key := []byte(secret)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func ComputeSignature(appKey, Secret, method, nowdate, uuidV4 string, timestamp int64, url string) string {
	message := fmt.Sprintf("%s\n*/*\napplication/json\n%s\nx-ca-key:%s\nx-ca-nonce:%s\nx-ca-timestamp:%d\n%s",
		method, nowdate, appKey, uuidV4, timestamp, url)
	return ComputeHmac256(message, Secret)
}
