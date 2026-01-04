package ldb

import (
	"io"
	"log"
	"net/http"

	"github.com/t-toum/lago-payment/config"
	"github.com/t-toum/lago-payment/internal/crypto"
	"github.com/t-toum/lago-payment/models"
)

func WebhookHandler(cfg config.LDBConfig, handler func(callback models.Callback)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		// 1️⃣ Read raw body (base64 encrypted)
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read body error", http.StatusBadRequest)
			return
		}
		// 2️⃣ Decrypt payload
		data, err := crypto.DecryptData[models.LDBPaymentCallback](
			string(raw),
			cfg.DecryptKey,
		)
		if err != nil {
			log.Printf("LDB decrypt error: %v", err)
			http.Error(w, "decrypt error", http.StatusBadRequest)
			return
		}

		// 3️⃣ Validate decrypted payload (🔥 IMPORTANT)
		if err := validateCallback(data); err != nil {
			log.Printf("Invalid LDB callback: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// 4️⃣ Parse to internal model
		cb := parseCallback(data)

		// 5️⃣ Hand off to business layer (⚠️ must be idempotent)
		handler(cb)

		// 6️⃣ LDB requires HTTP 200 only
		w.WriteHeader(http.StatusOK)

	}
}
