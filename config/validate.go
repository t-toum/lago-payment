package config

import "errors"

func (c *LDBConfig) Validate() error {
	if c.URLPayment == "" {
		return errors.New("ldb: URLPayment required")
	}
	if c.MerchID == "" {
		return errors.New("ldb: MerchID required")
	}
	return nil
}
