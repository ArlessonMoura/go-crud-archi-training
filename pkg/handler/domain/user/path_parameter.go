package user

import "errors"

type UserPathParam struct {
	ID string
}

func (p *UserPathParam) Validate() error {
	if p.ID == "" {
		return errors.New("user id is required")
	}
	return nil
}