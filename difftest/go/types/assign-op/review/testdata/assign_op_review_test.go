package types

import (
	"go/token"
	"math"
	"testing"
)

func TestGoLeanAssignOpReview(t *testing.T) {
	for _, witness := range []struct {
		input, want token.Token
	}{
		{math.MinInt, token.ILLEGAL},
		{-1, token.ILLEGAL},
		{token.IDENT - 1, token.ILLEGAL},
		{token.AND_NOT, token.ILLEGAL},
		{token.ADD_ASSIGN, token.ADD},
		{token.SHR_ASSIGN, token.SHR},
		{token.AND_NOT_ASSIGN, token.AND_NOT},
		{token.LAND, token.ILLEGAL},
		{token.TILDE + 1, token.ILLEGAL},
		{math.MaxInt, token.ILLEGAL},
	} {
		if got := assignOp(witness.input); got != witness.want {
			t.Errorf("assignOp(%d) = %d, want %d", witness.input, got, witness.want)
		}
	}
}
