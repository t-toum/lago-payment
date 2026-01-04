package ldb

import (
	"fmt"

	"github.com/t-toum/lago-payment/client"
)

func signatureHeader(keyID string, body []byte) string {
	sig := client.SignSHA256Base64(body)
	return fmt.Sprintf(`keyId="%s",signature="%s"`, keyID, sig)
}
