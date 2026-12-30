// Package pow calculates difficulty targets and checks block hashes against
// them. It uses integers and exact ratios only, never floating point.
package pow

import (
	"bytes"
	"errors"
	"math/big"

	"galben.org/node/internal/monetary"
)

// Parameters holds the difficulty settings of one network.
type Parameters struct {
	BaseDifficulty           uint64
	DifficultyGrowthInterval uint64
}

// ErrTarget reports invalid inputs, a wrong target or insufficient work.
var ErrTarget = errors.New("invalid proof-of-work target")

// Logarithm returns floor-iterated log2(1 + height/interval) in Q64.
func Logarithm(height, interval uint64) (*big.Int, error) {
	if interval == 0 {
		return nil, ErrTarget
	}
	d := new(big.Int).SetUint64(interval)
	n := new(big.Int).Add(d, new(big.Int).SetUint64(height))
	// Find the integer part of the logarithm. The loop doubles d until n/d
	// lies in [1,2).
	var whole uint64
	twice := new(big.Int)
	for n.Cmp(twice.Lsh(d, 1)) >= 0 {
		d.Set(twice)
		whole++
	}
	// Hold the remaining ratio in fixed point with 128 fractional bits.
	value := n.Lsh(n, LogInternalPrecisionBits)
	value.Quo(value, d)
	result := new(big.Int).Lsh(new(big.Int).SetUint64(whole), LogPrecisionBits)
	// The threshold is the value 2 in the same fixed-point format.
	threshold := new(big.Int).Lsh(big.NewInt(1), LogInternalPrecisionBits+1)
	// Extract one fractional bit per step. Squaring the ratio doubles its
	// logarithm, so a result of 2 or more means that the bit is set.
	for bit := LogPrecisionBits - 1; bit >= 0; bit-- {
		value.Mul(value, value).Rsh(value, LogInternalPrecisionBits)
		if value.Cmp(threshold) >= 0 {
			value.Rsh(value, 1)
			result.SetBit(result, bit, 1)
		}
	}
	return result, nil
}

// Difficulty returns the exact ratio used before flooring the target.
func (p Parameters) Difficulty(height uint64, fees monetary.Amount) (*big.Rat, error) {
	if height == 0 || p.BaseDifficulty <= 1 {
		return nil, ErrTarget
	}
	// factor/FeeRateDenominator is the fee multiplier, 1 + fees*rate.
	factor := new(big.Int).Mul(fees.Units(), big.NewInt(FeeRateNumerator))
	factor.Add(factor, big.NewInt(FeeRateDenominator))
	if factor.Cmp(big.NewInt(MaxBlockWorkMultiplier*FeeRateDenominator)) > 0 {
		return nil, ErrTarget
	}
	log, err := Logarithm(height, p.DifficultyGrowthInterval)
	if err != nil {
		return nil, err
	}
	// Combine base * (1 + log2) * factor as a single exact fraction.
	scale := new(big.Int).Lsh(big.NewInt(1), LogPrecisionBits)
	num := new(big.Int).Add(log, scale)
	num.Mul(num, new(big.Int).SetUint64(p.BaseDifficulty)).Mul(num, factor)
	den := new(big.Int).Mul(scale, big.NewInt(FeeRateDenominator))
	return new(big.Rat).SetFrac(num, den), nil
}

// Target returns floor(2^512/difficulty) as a big-endian integer. A higher
// difficulty gives a lower target.
func (p Parameters) Target(height uint64, fees monetary.Amount) ([HashSize]byte, error) {
	var out [HashSize]byte
	difficulty, err := p.Difficulty(height, fees)
	if err != nil {
		return out, err
	}
	// Dividing by num/den is the same as multiplying by den/num.
	n := new(big.Int).Lsh(difficulty.Denom(), HashBits)
	n.Quo(n, difficulty.Num())
	if n.Sign() == 0 || n.BitLen() > HashBits {
		return out, ErrTarget
	}
	n.FillBytes(out[:])
	return out, nil
}

// Bounds returns the targets for the highest and lowest possible fees at this
// height. They allow a header check before the fees in the body are known.
func (p Parameters) Bounds(height uint64, maxFees monetary.Amount) (low, high [HashSize]byte, err error) {
	// Higher fees raise the difficulty, so maxFees gives the lowest target.
	low, err = p.Target(height, maxFees)
	if err != nil {
		return
	}
	high, err = p.Target(height, monetary.Amount{})
	return
}

// CheckRange requires low <= target <= high and hash < target. Fixed-size
// big-endian values can be compared as bytes.
func CheckRange(hash, target, low, high [HashSize]byte) error {
	if bytes.Compare(target[:], low[:]) < 0 || bytes.Compare(target[:], high[:]) > 0 || bytes.Compare(hash[:], target[:]) >= 0 {
		return ErrTarget
	}
	return nil
}

// Verify checks the final proof of work. The declared target must match the
// one calculated from the real fee total.
func (p Parameters) Verify(height uint64, fees monetary.Amount, hash, target [HashSize]byte) error {
	expected, err := p.Target(height, fees)
	if err != nil {
		return err
	}
	return CheckRange(hash, target, expected, expected)
}
