package customer

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CustomerQueryParam struct {
	Page  int
	Limit int
}

func NewCustomerQueryParam(c *gin.Context) (*CustomerQueryParam, error) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	q := &CustomerQueryParam{
		Page:  page,
		Limit: limit,
	}

	return q, q.Validate()
}

func (q *CustomerQueryParam) Validate() error {
	if q.Page < 1 {
		return errors.New("page must be >= 1")
	}
	if q.Limit < 1 || q.Limit > 100 {
		return errors.New("limit must be between 1 and 100")
	}
	return nil
}
