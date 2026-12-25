package pow

import (
	"fmt"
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
