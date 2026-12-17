package thresholds

import "testing"

// Attribute 188 (Command_Timeout) is reported by Seagate drives as three
// packed 16-bit counters. smartctl usually splits them ("1 1 1"), but some
// SATA drives behind a SAS expander only expose the packed 48-bit decimal
// (4295032833 == 0x0001_0001_0001), which used to be scored as a single
// multi-billion counter and raised a false ScrutinyFailure.
func TestAtaAttribute188Transform(t *testing.T) {
	transform := AtaMetadata[188].Transform
	if transform == nil {
		t.Fatal("attribute 188 has no Transform")
	}

	tests := []struct {
		name      string
		rawValue  int64
		rawString string
		want      int64
	}{
		{name: "no timeouts", rawValue: 0, rawString: "0", want: 0},
		{name: "space separated zeros", rawValue: 0, rawString: "0 0 0", want: 0},
		{name: "space separated single timeout", rawValue: 4295032833, rawString: "1 1 1", want: 1},
		{name: "packed decimal single timeout", rawValue: 4295032833, rawString: "4295032833", want: 1},
		{name: "packed decimal, high counter only", rawValue: 4294967296, rawString: "4294967296", want: 1},
		{name: "packed decimal, low counter highest", rawValue: 4294967301, rawString: "4294967301", want: 5},
		{name: "first packed boundary", rawValue: 65536, rawString: "65536", want: 1},
		{name: "small single counter stays as is", rawValue: 200, rawString: "200", want: 200},
		{name: "single timeout stays as is", rawValue: 1, rawString: "1", want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := transform(0, tt.rawValue, tt.rawString); got != tt.want {
				t.Errorf("transform(rawValue=%d, rawString=%q) = %d, want %d", tt.rawValue, tt.rawString, got, tt.want)
			}
		})
	}
}
