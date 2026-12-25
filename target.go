package pow

import (
	"bytes"
	"errors"
	"math/big"

	"galben.org/node/internal/monetary"
)

type Parameters struct {
	BaseDifficulty           uint64
	DifficultyGrowthInterval uint64
}

var ErrTarget = errors.New("invalid proof-of-work target")

// Logarithm returns floor-iterated log2(1 + height/interval) in Q64.
func Logarithm(height, interval uint64) (*big.Int, error) {
	if interval == 0 {
		return nil, ErrTarget
	}
	d := new(big.Int).SetUint64(interval)
	n := new(big.Int).Add(d, new(big.Int).SetUint64(height))
	var whole uint64
	twice := new(big.Int)
	for n.Cmp(twice.Lsh(d, 1)) >= 0 {
		d.Set(twice)
		whole++
	}
	value := n.Lsh(n, LogInternalPrecisionBits)
	value.Quo(value, d)
	result := new(big.Int).Lsh(new(big.Int).SetUint64(whole), LogPrecisionBits)
	threshold := new(big.Int).Lsh(big.NewInt(1), LogInternalPrecisionBits+1)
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
	factor := new(big.Int).Mul(fees.Units(), big.NewInt(FeeRateNumerator))
	factor.Add(factor, big.NewInt(FeeRateDenominator))
	if factor.Cmp(big.NewInt(MaxBlockWorkMultiplier*FeeRateDenominator)) > 0 {
		return nil, ErrTarget
	}
	log, err := Logarithm(height, p.DifficultyGrowthInterval)
	if err != nil {
		return nil, err
	}
	scale := new(big.Int).Lsh(big.NewInt(1), LogPrecisionBits)
	num := new(big.Int).Add(log, scale)
	num.Mul(num, new(big.Int).SetUint64(p.BaseDifficulty)).Mul(num, factor)
	den := new(big.Int).Mul(scale, big.NewInt(FeeRateDenominator))
	return new(big.Rat).SetFrac(num, den), nil
}

func (p Parameters) Target(height uint64, fees monetary.Amount) ([HashSize]byte, error) {
	var out [HashSize]byte
	difficulty, err := p.Difficulty(height, fees)
	if err != nil {
		return out, err
	}
	n := new(big.Int).Lsh(difficulty.Denom(), HashBits)
	n.Quo(n, difficulty.Num())
	if n.Sign() == 0 || n.BitLen() > HashBits {
		return out, ErrTarget
	}
	n.FillBytes(out[:])
	return out, nil
}

func (p Parameters) Bounds(height uint64, maxFees monetary.Amount) (low, high [HashSize]byte, err error) {
	low, err = p.Target(height, maxFees)
	if err != nil {
		return
	}
	high, err = p.Target(height, monetary.Amount{})
	return
}

func CheckRange(hash, target, low, high [HashSize]byte) error {
	if bytes.Compare(target[:], low[:]) < 0 || bytes.Compare(target[:], high[:]) > 0 || bytes.Compare(hash[:], target[:]) >= 0 {
		return ErrTarget
	}
	return nil
}

func (p Parameters) Verify(height uint64, fees monetary.Amount, hash, target [HashSize]byte) error {
	expected, err := p.Target(height, fees)
	if err != nil {
		return err
	}
	return CheckRange(hash, target, expected, expected)
}
