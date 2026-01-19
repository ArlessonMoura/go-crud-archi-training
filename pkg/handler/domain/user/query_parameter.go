package user

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserQueryParam struct {
	Page  int
	Limit int
}

func NewUserQueryParam(c *gin.Context) (*UserQueryParam, error) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	q := &UserQueryParam{
		Page:  page,
		Limit: limit,
	}

	return q, q.Validate()
}

func (q *UserQueryParam) Validate() error {
	if q.Page < 1 {
		return errors.New("page must be >= 1")
	}
	if q.Limit < 1 || q.Limit > 100 {
		return errors.New("limit must be between 1 and 100")
	}
	return nil
}
