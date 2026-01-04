package client

import (
	"crypto/sha256"
	"encoding/base64"
)

func SignSHA256Base64(data []byte) string {
	hash := sha256.Sum256(data)
	return base64.StdEncoding.EncodeToString(hash[:])
}
