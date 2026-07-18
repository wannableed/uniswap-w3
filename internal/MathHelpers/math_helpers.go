package MathHelpers

import (
	"errors"
	"math"
	"math/big"
)

// Uniswap V3 tick bounds (TickMath.sol).
const (
	MinTick = -887272
	MaxTick = 887272
)

var ErrTickOutOfRange = errors.New("tick outside Uniswap V3 MIN_TICK/MAX_TICK")

func SqrtPriceX96ToPrice(x *big.Int) *big.Float {
	xFloat := new(big.Float).SetInt(x)
	q96 := new(big.Float).SetInt(new(big.Int).Lsh(big.NewInt(1), 96))
	semi := new(big.Float).Quo(xFloat, q96)
	return new(big.Float).Mul(semi, semi)
}

// TickToSqrtPriceX96 returns sqrt(1.0001^tick) * 2^96 (Q64.96), same as TickMath.getSqrtRatioAtTick.
func TickToSqrtPriceX96(tick *big.Int) (*big.Int, error) {
	if tick == nil {
		return nil, errors.New("nil tick")
	}
	minB, maxB := big.NewInt(MinTick), big.NewInt(MaxTick)
	if tick.Cmp(minB) < 0 || tick.Cmp(maxB) > 0 {
		return nil, ErrTickOutOfRange
	}
	return getSqrtRatioAtTick(int32(tick.Int64())), nil
}

// getSqrtRatioAtTick is a port of TickMath.getSqrtRatioAtTick (Uniswap v3-core v1.0.0).
func getSqrtRatioAtTick(tick int32) *big.Int {
	var absTick uint64
	if tick < 0 {
		absTick = uint64(-int64(tick))
	} else {
		absTick = uint64(tick)
	}

	ratio := new(big.Int)
	if absTick&1 != 0 {
		ratio.SetString("fffcb933bd6fad37aa2d162d1a594001", 16)
	} else {
		ratio.SetString("100000000000000000000000000000000", 16)
	}

	mulShift := func(mask uint64, hx string) {
		if absTick&mask == 0 {
			return
		}
		m := new(big.Int)
		m.SetString(hx, 16)
		ratio.Mul(ratio, m)
		ratio.Rsh(ratio, 128)
	}

	mulShift(0x2, "fff97272373d413259a46990580e213a")
	mulShift(0x4, "fff2e50f5f656932ef12357cf3c7fdcc")
	mulShift(0x8, "ffe5caca7e10e4e61c3624eaa0941cd0")
	mulShift(0x10, "ffcb9843d60f6159c9db58835c926644")
	mulShift(0x20, "ff973b41fa98c081472e6896dfb254c0")
	mulShift(0x40, "ff2ea16466c96a3843ec78b326b52861")
	mulShift(0x80, "fe5dee046a99a2a811c461f1969c3053")
	mulShift(0x100, "fcbe86c7900a88aedcffc83b479aa3a4")
	mulShift(0x200, "f987a7253ac413176f2b074cf7815e54")
	mulShift(0x400, "f3392b0822b70005940c7a398e4b70f3")
	mulShift(0x800, "e7159475a2c29b7443b29c7fa6e889d9")
	mulShift(0x1000, "d097f3bdfd2022b8845ad8f792aa5825")
	mulShift(0x2000, "a9f746462d870fdf8a65dc1f90e061e5")
	mulShift(0x4000, "70d869a156d2a1b890bb3df62baf32f7")
	mulShift(0x8000, "31be135f97d08fd981231505542fcfa6")
	mulShift(0x10000, "9aa508b5b7a84e1c677de54f3e99bc9")
	mulShift(0x20000, "5d6af8dedb81196699c329225ee604")
	mulShift(0x40000, "2216e584f5fa1ea926041bedfe98")
	mulShift(0x80000, "48a170391f7dc42444e8fa2")

	if tick > 0 {
		maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
		ratio.Div(maxUint256, ratio)
	}

	low32Mask := new(big.Int).SetUint64(1<<32 - 1)
	low32 := new(big.Int).And(ratio, low32Mask)
	round := uint64(0)
	if low32.Sign() != 0 {
		round = 1
	}
	out := new(big.Int).Rsh(ratio, 32)
	out.Add(out, new(big.Int).SetUint64(round))
	return out
}

func RawPriceToHuman(raw *big.Float, dec0, dec1 uint8) *big.Float {
	exp := int(dec0) - int(dec1)
	power := new(big.Float).SetFloat64(math.Pow10(exp))
	return new(big.Float).Mul(raw, power)
}
