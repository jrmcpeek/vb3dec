package main

import (
	"path/filepath"
	"testing"

	"vb3dec/internal/fixture"
	"vb3dec/pkg/frm"
	"vb3dec/pkg/ne"
)

func TestProtectFileSmokeTest(t *testing.T) {
	src := fixture.Path(t, fixture.Synthetic, "smoketest", "SMOKETST.EXE")
	dst := filepath.Join(t.TempDir(), "SMOKETST_VG.EXE")

	stats, err := protectFile(src, dst)
	if err != nil {
		t.Fatalf("protectFile failed: %v", err)
	}
	if stats.strippedForms != 1 || stats.strippedTables != 1 {
		t.Fatalf("expected 1 stripped form and 1 stripped table, got %+v", stats)
	}

	f, err := ne.Open(dst)
	if err != nil {
		t.Fatalf("ne.Open(%s) failed: %v", dst, err)
	}
	proj, err := frm.ParseVBProject(f)
	if err != nil {
		t.Fatalf("ParseVBProject failed: %v", err)
	}
	if !proj.VBGuard {
		t.Errorf("expected VBGuard=true on protected output")
	}
	if len(proj.Forms) != 1 {
		t.Errorf("expected 1 form, got %d", len(proj.Forms))
	}
}
