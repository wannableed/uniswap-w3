package MathHelpers

import (
	"math/big"
)

// UnclaimedFeesFromFeeGrowth рассчитывает незабранные комиссии для одного токена позиции
// (token0 или token1), подставив соответствующие *X128: global, outside на lower/upper,
// feeGrowthInsideLast из positions().
//
// tickCurrent — из slot0().tick; tickLower, tickUpper — из positions();
// liquidity — из positions().liquidity.
func UnclaimedFeesFromFeeGrowth(
	liquidity *big.Int,
	tickCurrent, tickLower, tickUpper *big.Int,
	feeGrowthGlobalX128 *big.Int,
	lowerFeeGrowthOutsideX128 *big.Int,
	upperFeeGrowthOutsideX128 *big.Int,
	feeGrowthInsideLastX128 *big.Int,
) *big.Int {
	insideNow := feeGrowthInsideX128(
		tickCurrent, tickLower, tickUpper,
		feeGrowthGlobalX128,
		lowerFeeGrowthOutsideX128,
		upperFeeGrowthOutsideX128,
	)
	delta := feeGrowthDelta(feeGrowthInsideLastX128, insideNow)

	out := new(big.Int).Mul(new(big.Int).Set(liquidity), delta)
	return out.Rsh(out, 128)
}

// feeGrowthInsideX128 — текущий f_r(t_1) внутри диапазона [tickLower, tickUpper).
func feeGrowthInsideX128(
	tickCurrent, tickLower, tickUpper *big.Int,
	feeGrowthGlobalX128 *big.Int,
	lowerFeeGrowthOutsideX128 *big.Int,
	upperFeeGrowthOutsideX128 *big.Int,
) *big.Int {
	two256 := new(big.Int).Lsh(big.NewInt(1), 256)
	var inside *big.Int
	switch {
	case tickCurrent.Cmp(tickLower) < 0:
		inside = new(big.Int).Sub(lowerFeeGrowthOutsideX128, upperFeeGrowthOutsideX128)
	case tickCurrent.Cmp(tickUpper) < 0:
		inside = new(big.Int).Sub(feeGrowthGlobalX128, lowerFeeGrowthOutsideX128)
		inside.Sub(inside, upperFeeGrowthOutsideX128)
	default:
		inside = new(big.Int).Sub(upperFeeGrowthOutsideX128, lowerFeeGrowthOutsideX128)
	}
	inside.Mod(inside, two256)
	return inside
}

// feeGrowthDelta = |insideNow - insideLast| по модулю 2^256 в «правильную сторону»
// (как сравнение last и now в Position.update).
func feeGrowthDelta(feeGrowthInsideLastX128, feeGrowthInsideNowX128 *big.Int) *big.Int {
	two256 := new(big.Int).Lsh(big.NewInt(1), 256)
	if feeGrowthInsideNowX128.Cmp(feeGrowthInsideLastX128) < 0 {
		x := new(big.Int).Sub(feeGrowthInsideLastX128, feeGrowthInsideNowX128)
		x.Mod(x, two256)
		return x
	}
	x := new(big.Int).Sub(feeGrowthInsideNowX128, feeGrowthInsideLastX128)
	x.Mod(x, two256)
	return x
}
