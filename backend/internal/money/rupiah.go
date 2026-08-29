package money

import (
	"errors"
	"math"
)

var ErrOverflow = errors.New("rupiah value overflow")

func Add(left, right int64) (int64, error) {
	if left < 0 || right < 0 || left > math.MaxInt64-right {
		return 0, ErrOverflow
	}
	return left + right, nil
}

func Multiply(value int64, quantity int32) (int64, error) {
	if value < 0 || quantity < 0 {
		return 0, ErrOverflow
	}
	if quantity != 0 && value > math.MaxInt64/int64(quantity) {
		return 0, ErrOverflow
	}
	return value * int64(quantity), nil
}
