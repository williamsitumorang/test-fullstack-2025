package main

import (
	"math/big"
)


func F(n int) *big.Int {
	if n <= 1 {
		return big.NewInt(1)
	}

	fact := big.NewInt(1)
	for i := 2; i <= n; i++ {
		fact.Mul(fact, big.NewInt(int64(i)))
	}

	twoPowN := new(big.Int).Exp(big.NewInt(2), big.NewInt(int64(n)), nil)

	num := new(big.Int).Add(fact, new(big.Int).Sub(twoPowN, big.NewInt(1)))
	res := new(big.Int).Quo(num, twoPowN)

	return res
}
