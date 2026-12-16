package database

import "testing"

func TestFluxStringEscaper(t *testing.T) {
	cases := map[string]string{
		`0x5000c5002df89099`:           `0x5000c5002df89099`,
		`x") |> to(bucket: "evil") //`: `x\") |> to(bucket: \"evil\") //`,
		`x\") |> yield() //`:           `x\\\") |> yield() //`,
		`${secrets.get(key: "k")}`:     `\${secrets.get(key: \"k\")}`,
	}
	for in, want := range cases {
		if got := fluxStringEscaper.Replace(in); got != want {
			t.Errorf("escape(%q) = %q, want %q", in, got, want)
		}
	}
}
