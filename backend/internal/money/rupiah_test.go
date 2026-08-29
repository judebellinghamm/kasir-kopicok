package money

import (
	"errors"
	"math"
	"testing"
)

func TestMultiplyRupiah(t *testing.T) {
	got, err := Multiply(15_000, 3)
	if err != nil || got != 45_000 {
		t.Fatalf("Multiply() = %d, %v; want 45000, nil", got, err)
	}
}

func TestRupiahOverflow(t *testing.T) {
	if _, err := Multiply(math.MaxInt64, 2); !errors.Is(err, ErrOverflow) {
		t.Fatalf("Multiply overflow error = %v, want ErrOverflow", err)
	}
	if _, err := Add(math.MaxInt64, 1); !errors.Is(err, ErrOverflow) {
		t.Fatalf("Add overflow error = %v, want ErrOverflow", err)
	}
}
