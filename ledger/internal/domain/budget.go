package domain

import "strings"

type Budget struct {
	UserID   int64
	Category string
	Limit    int
	Period   string
}

func (b Budget) Validate() error {
	if b.Limit <= 0 {
		return ErrInvalidLimit
	}
	if strings.TrimSpace(b.Category) == "" {
		return ErrEmptyCategory
	}
	return nil
}
