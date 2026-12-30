// Fixed vectors of the logarithm and the target.

package pow

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"galben.org/node/internal/monetary"
)

func TestTargetVectors(t *testing.T) {
	p := Parameters{BaseDifficulty: 1000, DifficultyGrowthInterval: 105120}
	for _, tc := range []struct {
		h                 uint64
		fees, log, target string
	}{
		{1, "0.00000000", "253166853238800", "004188fc5a100f9a521dacbaa38274b1a32f4715e7cecc7be9150f5229df333dcf82e7b813623ea3812c0bc93a3295a912195298de417e512468cfdfb10f87fc"},
		{105120, "0.00000000", "18446744073709551616", "0020c49ba5e353f7ced916872b020c49ba5e353f7ced916872b020c49ba5e353f7ced916872b020c49ba5e353f7ced916872b020c49ba5e353f7ced916872b02"},
		{105120, "1.99980000", "18446744073709551616", "001dca139c1a6dc2847e2ad14b255fbf48593cdd9fa0735bfb4c82815d6de0e7174a0af88a807d69c85131d3357a9848bded012f4175b5218650ab2d57b9021b"},
		{123456789, "0.00012345", "188137995444693646627", "0005da17be25e06d591dda8590a12b19db556afc8a4c6f292d2b729a8eeb1b1e67499c8e968a152531dbd5558ef2f4e7f0cc774c18adc743fc365f51280d496e"},
		{18446744073709551615, "1.99980000", "872868982291639021362", "00013ba8ea537c52137c203935614d69c3ea7082695c55682613df922c643e53459ccb77b966301dfcdeb68982028d2caff7ecde7c426b96e41e61b6bfb19d33"},
	} {
		fees, err := monetary.ParseGLB(tc.fees)
		if err != nil {
			t.Fatal(err)
		}
		log, err := Logarithm(tc.h, 105120)
		if err != nil || log.String() != tc.log {
			t.Fatal(tc.h, log, err)
		}
		target, err := p.Target(tc.h, fees)
		if err != nil || fmt.Sprintf("%x", target) != tc.target {
			t.Fatal(tc.h, err)
		}
		if p.Verify(tc.h, fees, target, target) == nil {
			t.Fatal("exclusive threshold")
		}
		if p.Verify(tc.h, fees, [64]byte{}, target) != nil {
			t.Fatal("lower hash")
		}
		target[63] ^= 1
		if p.Verify(tc.h, fees, [64]byte{}, target) == nil {
			t.Fatal("altered target")
		}
	}
	if _, err := p.Target(0, monetary.Amount{}); err == nil {
		t.Fatal("genesis target")
	}
	if _, err := p.Target(1, monetary.Amount{0: 1}); err == nil {
		t.Fatal("work cap")
	}
	if _, err := Logarithm(1, 0); err == nil {
		t.Fatal("zero interval")
	}
}

// Independent targets for base 1000 and interval 105120 at height 105120.
const (
	targetNoFees  = "0020c49ba5e353f7ced916872b020c49ba5e353f7ced916872b020c49ba5e353f7ced916872b020c49ba5e353f7ced916872b020c49ba5e353f7ced916872b02"
	targetMaxFees = "001dca139c1a6dc2847e2ad14b255fbf48593cdd9fa0735bfb4c82815d6de0e7174a0af88a807d69c85131d3357a9848bded012f4175b5218650ab2d57b9021b"
	targetWorkCap = "0010624dd2f1a9fbe76c8b4395810624dd2f1a9fbe76c8b4395810624dd2f1a9fbe76c8b4395810624dd2f1a9fbe76c8b4395810624dd2f1a9fbe76c8b439581"
)

func parseTarget(t *testing.T, s string) (out [HashSize]byte) {
	t.Helper()
	raw, err := hex.DecodeString(s)
	if err != nil || len(raw) != len(out) {
		t.Fatal("invalid target literal", len(raw), err)
	}
	copy(out[:], raw)
	return out
}

func parseFees(t *testing.T, s string) monetary.Amount {
	t.Helper()
	fees, err := monetary.ParseGLB(s)
	if err != nil {
		t.Fatal(err)
	}
	return fees
}

func offset(v [HashSize]byte, delta int64) (out [HashSize]byte) {
	n := new(big.Int).SetBytes(v[:])
	n.Add(n, big.NewInt(delta)).FillBytes(out[:])
	return out
}

func TestBounds(t *testing.T) {
	p := Parameters{BaseDifficulty: 1000, DifficultyGrowthInterval: 105120}
	for _, tc := range []struct{ maxFees, low string }{
		{"0.00000000", targetNoFees},
		{"1.99980000", targetMaxFees},
		{"20.00000000", targetWorkCap},
	} {
		low, high, err := p.Bounds(105120, parseFees(t, tc.maxFees))
		if err != nil || low != parseTarget(t, tc.low) || high != parseTarget(t, targetNoFees) {
			t.Fatalf("%s GLB: low %x, high %x, error %v", tc.maxFees, low, high, err)
		}
	}
}

func TestInvalidInputs(t *testing.T) {
	valid := Parameters{BaseDifficulty: 1000, DifficultyGrowthInterval: 105120}
	for _, tc := range []struct {
		name   string
		p      Parameters
		height uint64
		fees   string
	}{
		{"zero height", valid, 0, "0"},
		{"zero base", Parameters{0, 1}, 1, "0"},
		{"base one", Parameters{1, 1}, 1, "0"},
		{"zero interval", Parameters{2, 0}, 1, "0"},
		{"fees above the work cap", valid, 1, "20.00000001"},
	} {
		fees := parseFees(t, tc.fees)
		if _, err := tc.p.Target(tc.height, fees); !errors.Is(err, ErrTarget) {
			t.Error(tc.name, "Target:", err)
		}
		if _, _, err := tc.p.Bounds(tc.height, fees); !errors.Is(err, ErrTarget) {
			t.Error(tc.name, "Bounds:", err)
		}
		if err := tc.p.Verify(tc.height, fees, [HashSize]byte{}, [HashSize]byte{63: 1}); !errors.Is(err, ErrTarget) {
			t.Error(tc.name, "Verify:", err)
		}
	}
}

func TestCheckRange(t *testing.T) {
	low, high := parseTarget(t, targetMaxFees), parseTarget(t, targetNoFees)
	middle := offset(low, 1)
	var zero [HashSize]byte
	for _, tc := range []struct {
		name                    string
		hash, target, low, high [HashSize]byte
		valid                   bool
	}{
		{"low target", zero, low, low, high, true},
		{"inner target", zero, middle, low, high, true},
		{"high target", zero, high, low, high, true},
		{"target below low", zero, offset(low, -1), low, high, false},
		{"target above high", zero, offset(high, 1), low, high, false},
		{"reversed bounds", zero, middle, high, low, false},
		{"hash below target", offset(middle, -1), middle, low, high, true},
		{"hash equal to target", middle, middle, low, high, false},
		{"hash above target", offset(middle, 1), middle, low, high, false},
	} {
		err := CheckRange(tc.hash, tc.target, tc.low, tc.high)
		if tc.valid && err != nil || !tc.valid && !errors.Is(err, ErrTarget) {
			t.Errorf("%s: valid %v, error %v", tc.name, tc.valid, err)
		}
	}
	// The final check requires the exact target, not just one within the bounds.
	p := Parameters{BaseDifficulty: 1000, DifficultyGrowthInterval: 105120}
	if err := p.Verify(105120, monetary.Amount{}, zero, middle); !errors.Is(err, ErrTarget) {
		t.Error("inner target passed the final check:", err)
	}
	if err := p.Verify(105120, monetary.Amount{}, zero, high); err != nil {
		t.Error("exact target rejected:", err)
	}
}
