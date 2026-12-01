package frm

import (
	"encoding/binary"
	"testing"
)

func TestLooksLikeRealFRMFilename(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"MAIN.FRM", true},
		{"a.frm", true},
		{"FRM1.FRM", true},
		{"M", false},
		{".FRM", false},
		{"", false},
		{"MAIN.BAS", false},
		{"A\x01B.FRM", false},
		{"A\r.FRM", false},
	}
	for _, tc := range tests {
		if got := looksLikeRealFRMFilename(tc.name); got != tc.want {
			t.Errorf("looksLikeRealFRMFilename(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func appendFormRecord(dst []byte, resID uint16, rawName []byte) []byte {
	hdr := make([]byte, 11)
	hdr[0] = 0x46 // 'F'
	hdr[1] = byte(len(rawName))
	binary.LittleEndian.PutUint16(hdr[2:4], resID)
	dst = append(dst, hdr...)
	dst = append(dst, rawName...)
	dst = append(dst, 0, 0) // subCount = 0
	return dst
}

func TestParseVBProjectCorruptedFormFileName(t *testing.T) {
	projData := make([]byte, 19) // minimal T1267 header
	projData = appendFormRecord(projData, 4, []byte("MAIN.FRM\x00"))
	projData = appendFormRecord(projData, 6, []byte{'M', 0, 0, 0, 0, 0, '\r', 0})
	projData = appendFormRecord(projData, 8, []byte("A\x01B.FRM"))
	projData = appendFormRecord(projData, 10, []byte{'P', 0, '\r'})
	projData = append(projData, 0) // terminator

	nameTables := map[uint16][]string{
		5: {"frmMain"},
		7: {"mm2"},
		9: {"frmCtrl"},
	}

	info, err := parseVBProjectData(projData, func(resID uint16) []string {
		return nameTables[resID]
	})
	if err != nil {
		t.Fatalf("parseVBProjectData failed: %v", err)
	}
	if info.VBGuard {
		t.Errorf("VBGuard = true, want false for unprotected project with corrupted names")
	}

	want := []struct {
		file string
		form string
	}{
		{"MAIN.FRM", "frmMain"},
		{"mm2.FRM", "mm2"},
		{"frmCtrl.FRM", "frmCtrl"},
		{"FRM4.FRM", "frm4"},
	}
	if len(info.Forms) != len(want) {
		t.Fatalf("got %d forms, want %d", len(info.Forms), len(want))
	}
	for i, w := range want {
		got := info.Forms[i]
		if got.FileName != w.file || got.FormName != w.form {
			t.Errorf("form %d = {%q, %q}, want {%q, %q}", i+1, got.FileName, got.FormName, w.file, w.form)
		}
	}
}

func TestParseVBProjectVBGuardEmptyName(t *testing.T) {
	projData := make([]byte, 19)
	projData = appendFormRecord(projData, 4, nil)
	projData = append(projData, 0)

	info, err := parseVBProjectData(projData, func(uint16) []string { return nil })
	if err != nil {
		t.Fatalf("parseVBProjectData failed: %v", err)
	}
	if !info.VBGuard {
		t.Errorf("VBGuard = false, want true when form name and name table are both empty")
	}
	if len(info.Forms) != 1 || info.Forms[0].FileName != "FRM1.FRM" || info.Forms[0].FormName != "frm1" {
		t.Errorf("unexpected forms: %+v", info.Forms)
	}
}
