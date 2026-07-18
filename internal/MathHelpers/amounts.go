package MathHelpers

import (
	"errors"
	"math/big"
)

var (
	q96     = new(big.Int).Lsh(big.NewInt(1), 96)
	maxU128 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(1))
)

// MulDiv returns floor(a*b/denominator) for non-negative integers; 0 if denominator==0 (Solidity would revert).
func MulDiv(a, b, denominator *big.Int) *big.Int {
	if denominator.Sign() == 0 {
		return big.NewInt(0)
	}
	prod := new(big.Int).Mul(a, b)
	return prod.Div(prod, denominator)
}

func sortSqrt(sqrtA, sqrtB *big.Int) (low, high *big.Int) {
	low, high = new(big.Int).Set(sqrtA), new(big.Int).Set(sqrtB)
	if low.Cmp(high) > 0 {
		low, high = high, low
	}
	return low, high
}

// GetAmount0ForLiquidity — как LiquidityAmounts.getAmount0ForLiquidity (sqrt low < high).
func GetAmount0ForLiquidity(sqrtRatioAX96, sqrtRatioBX96, liquidity *big.Int) *big.Int {
	low, high := sortSqrt(sqrtRatioAX96, sqrtRatioBX96)
	if liquidity.Sign() == 0 {
		return big.NewInt(0)
	}
	numer1 := new(big.Int).Lsh(liquidity, 96)
	delta := new(big.Int).Sub(high, low)
	step := MulDiv(numer1, delta, high)
	return new(big.Int).Div(step, low)
}

// GetAmount1ForLiquidity — как LiquidityAmounts.getAmount1ForLiquidity.
func GetAmount1ForLiquidity(sqrtRatioAX96, sqrtRatioBX96, liquidity *big.Int) *big.Int {
	low, high := sortSqrt(sqrtRatioAX96, sqrtRatioBX96)
	if liquidity.Sign() == 0 {
		return big.NewInt(0)
	}
	delta := new(big.Int).Sub(high, low)
	return MulDiv(liquidity, delta, q96)
}

// GetAmountsForLiquidity — как LiquidityAmounts.getAmountsForLiquidity:
// при текущей sqrt цене sqrtRatioX96 и диапазоне [sqrtA, sqrtB] возвращает сырые amount0/amount1.
func GetAmountsForLiquidity(sqrtRatioX96, sqrtRatioAX96, sqrtRatioBX96, liquidity *big.Int) (amount0, amount1 *big.Int, err error) {
	if sqrtRatioX96 == nil || sqrtRatioAX96 == nil || sqrtRatioBX96 == nil || liquidity == nil {
		return nil, nil, errors.New("nil argument")
	}
	if sqrtRatioX96.Sign() <= 0 || sqrtRatioAX96.Sign() <= 0 || sqrtRatioBX96.Sign() <= 0 {
		return nil, nil, errors.New("sqrt price must be positive")
	}
	if liquidity.Sign() < 0 || liquidity.Cmp(maxU128) > 0 {
		return nil, nil, errors.New("liquidity must be uint128 range")
	}

	low, high := sortSqrt(sqrtRatioAX96, sqrtRatioBX96)
	sqrtX := new(big.Int).Set(sqrtRatioX96)

	amount0, amount1 = big.NewInt(0), big.NewInt(0)

	switch {
	case sqrtX.Cmp(low) <= 0:
		amount0 = GetAmount0ForLiquidity(low, high, liquidity)
	case sqrtX.Cmp(high) < 0:
		amount0 = GetAmount0ForLiquidity(sqrtX, high, liquidity)
		amount1 = GetAmount1ForLiquidity(low, sqrtX, liquidity)
	default:
		amount1 = GetAmount1ForLiquidity(low, high, liquidity)
	}
	return amount0, amount1, nil
}
