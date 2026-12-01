package pcode

import "testing"

func TestFormatOpenFlags(t *testing.T) {
	tests := []struct {
		flags uint16
		want  string
	}{
		{0x0001, "For Input"},
		{0x0002, "For Output"},
		{0x0004, "For Random"},
		{0x0008, "For Append"},
		{0x0020, "For Binary"},
		{0x0120, "For Binary Access Read"},
		{0x0220, "For Binary Access Write"},
		{0x0320, "For Binary Access Read Write"},
		{0x1020, "For Binary Lock Read Write"},
		{0x2020, "For Binary Lock Write"},
		{0x3020, "For Binary Lock Read"},
		{0x4020, "For Binary Shared"},
		{0x1304, "For Random Access Read Write Lock Read Write"},
		{0x4101, "For Input Access Read Shared"},
		// Unrecognized mode, Access, or Lock bits must return "" so they stay unhandled.
		{0x0000, ""},
		{0x0010, ""},
		{0x0420, ""},
		{0x5020, ""},
		{0xFFFF, ""},
	}

	for _, tc := range tests {
		if got := formatOpenFlags(tc.flags); got != tc.want {
			t.Errorf("formatOpenFlags(0x%04X) = %q, want %q", tc.flags, got, tc.want)
		}
	}
}
