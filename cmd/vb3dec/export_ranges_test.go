package main

import (
	"testing"

	"vb3dec/internal/fixture"
)

func TestExtractVerifiedRangesAllFixtures(t *testing.T) {
	targets := []string{
		fixture.Path(t, fixture.Synthetic, "smoketest", "SMOKETST.EXE"),
		fixture.Path(t, fixture.Synthetic, "syn_algo", "SYN_ALGO.EXE"),
		fixture.Path(t, fixture.Synthetic, "syn_asst", "SYN_ASST.EXE"),
		fixture.Path(t, fixture.Synthetic, "syn_game", "SYN_GAME.EXE"),
		fixture.Path(t, fixture.Synthetic, "syn_math", "SYN_MATH.EXE"),
		fixture.Path(t, fixture.Synthetic, "syn_strs", "SYN_STRS.EXE"),
		fixture.Path(t, fixture.Synthetic, "syn_ui_a", "SYN_UI_A.EXE"),
		fixture.Path(t, fixture.Synthetic, "syn_ui_b", "SYN_UI_B.EXE"),
		fixture.Path(t, fixture.Synthetic, "syn_util", "SYN_UTIL.EXE"),
		fixture.Path(t, fixture.FF, "FF.EXE"),
		fixture.Path(t, fixture.Bascode, "BASCODE.EXE"),
		fixture.Path(t, fixture.Empire, "EMPIRE.EXE"),
		fixture.Path(t, fixture.Blkrepl, "BLKREPL.EXE"),
		fixture.Path(t, fixture.QDialer, "QDIALER.EXE"),
		fixture.Path(t, fixture.VuGrafix, "VUGRAFIX.EXE"),
	}

	for _, path := range targets {
		ranges, err := extractVerifiedRanges(path)
		if err != nil {
			t.Fatalf("extractVerifiedRanges(%s) failed: %v", path, err)
		}
		if len(ranges) == 0 {
			t.Fatalf("extractVerifiedRanges(%s) returned 0 ranges", path)
		}

		var hasCode, hasRes bool
		for _, r := range ranges {
			if r.ClassID == classCode {
				hasCode = true
			}
			if r.ClassID == classResource {
				hasRes = true
			}
		}
		if !hasCode || !hasRes {
			t.Errorf("%s: expected both code and resource ranges (hasCode=%v, hasRes=%v)", path, hasCode, hasRes)
		}
	}
}
