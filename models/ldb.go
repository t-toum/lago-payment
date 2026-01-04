package models

import "time"

type LDBDeeplinkRequest struct {
	MerchantID   string  `json:"merchantId"`
	MerchantAcct string  `json:"merchantAcct"`
	CustomerID   string  `json:"customerId"`
	ReferentID   string  `json:"referentId"`
	Amount       float64 `json:"amount"`
	Remark       string  `json:"remark"`
	UrlBack      string  `json:"urlBack"`
	UrlCallBack  string  `json:"urlCallBack"`
	Channel      string  `json:"channel"`
	Additional1  string  `json:"additional1"`
	Additional2  string  `json:"additional2"`
	Additional3  string  `json:"additional3"`
	Additional4  string  `json:"additional4"`
}

type LDBDeeplink struct {
	Link string `json:"link"`
	QR   string `json:"qr"`
}
type LBDDeeplinkResponse struct {
	Status   string       `json:"status"`
	Message  string       `json:"message"`
	Deeplink *LDBDeeplink `json:"dataResponse"`
}

type LDBPaymentCallbackData struct {
	Additional1    string     `json:"additional1"`
	Additional2    string     `json:"additional2"`
	Additional3    string     `json:"additional3"`
	Additional4    string     `json:"additional4"`
	Amount         float64    `json:"amount"`
	ChangeFrom     string     `json:"changeFrom"`
	Channel        string     `json:"channel"`
	CreditAccount  string     `json:"creditAccount"`
	CreditAcctName string     `json:"creditAcctName"`
	CreditCurrency string     `json:"creditCurrency"`
	DateRequest    *time.Time `json:"dateRequest"`
	DateResponse   *time.Time `json:"dateResponse"`
	DebitAccount   string     `json:"debitAccount"`
	DebitAcctName  string     `json:"debitAcctName"`
	DebitCurrency  string     `json:"debitCurrency"`
	FeeAccount     string     `json:"feeAccount"`
	FeeAmount      float64    `json:"feeAmount"`
	LdbRef         string     `json:"ldbRef"`
	MerchRef       string     `json:"merchRef"`
	MerchantId     string     `json:"merchantId"`
	Mobile         string     `json:"mobile"`
	Remark         string     `json:"remark"`
}

type LDBPaymentCallback struct {
	Channel       string                 `json:"channel"`
	Data          LDBPaymentCallbackData `json:"data"`
	LdbRef        string                 `json:"ldbRef"`
	MerchantID    string                 `json:"merchantId"`
	MerchantRefNo string                 `json:"merchantRefNo"`
	Status        string                 `json:"status"`
}
