package customer

import "errors"

type CustomerPathParam struct {
	ID string
}

func (p *CustomerPathParam) Validate() error {
	if p.ID == "" {
		return errors.New("customer id is required")
	}
	return nil
}
