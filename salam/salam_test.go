package salam

import "testing"

func TestHalo(t *testing.T) {
	cases := map[string]string{
		"🐱 oren":  "Halo, 🐱 oren!",
		"":        "Halo, dunia!",
		"  Siti ": "Halo, Siti!",
	}
	for nama, mau := range cases {
		if dapat := Halo(nama); dapat != mau {
			t.Errorf("Halo(%q) = %q, mau %q", nama, dapat, mau)
		}
	}
}
