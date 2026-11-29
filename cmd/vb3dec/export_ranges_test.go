package main

import (
	"path/filepath"
	"testing"

	"vb3dec/internal/fixture"
	"vb3dec/pkg/frm"
	"vb3dec/pkg/ne"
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

		f, err := ne.Open(path)
		if err != nil {
			t.Fatalf("ne.Open(%s): %v", path, err)
		}
		forms, _, err := frm.ExtractForms(f, frm.ExtractOptions{VBXDirs: []string{filepath.Dir(path)}})
		if err != nil {
			t.Fatalf("ExtractForms(%s): %v", path, err)
		}
		var expectedAssetBytes int
		for _, ef := range forms {
			for _, a := range ef.Assets {
				expectedAssetBytes += len(a.Data)
			}
		}
		var exportedFormAssetBytes int
		for _, r := range ranges {
			if r.Subtype == "bitmap_asset" || r.Subtype == "icon_asset" {
				exportedFormAssetBytes += r.EndOffset - r.StartOffset
			}
		}
		if exportedFormAssetBytes < expectedAssetBytes {
			t.Errorf("%s: exported static asset bytes (%d) < extracted FRX asset bytes (%d)", path, exportedFormAssetBytes, expectedAssetBytes)
		}
	}
}
