package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestJalankan(t *testing.T) {
	// Jangan menunggu sungguhan saat menguji flag -jeda.
	asli := tidur
	tidur = func(time.Duration) {}
	t.Cleanup(func() { tidur = asli })

	cases := []struct {
		nama string
		args []string
		mau  string
	}{
		{"tanpa argumen", nil, "Halo, dunia!\n"},
		{"tanpa subcommand", []string{"-nama", "🐱 oren"}, "Halo, 🐱 oren!\n"},
		{"subcommand halo", []string{"halo", "-nama", "🐱 oren"}, "Halo, 🐱 oren!\n"},
		{"nama berulang", []string{"halo", "-nama", "🐱 oren", "-nama", "Siti"}, "Halo, 🐱 oren!\nHalo, Siti!\n"},
		{"kapital", []string{"halo", "-nama", "🐱 oren", "-kapital"}, "HALO, 🐱 OREN!\n"},
		{"ulang", []string{"ulang", "-kali", "3"}, "Halo, dunia!\nHalo, dunia!\nHalo, dunia!\n"},
		{"ulang dengan nama, nomor, dan jeda", []string{"ulang", "-nama", "🐱 oren", "-kali", "2", "-nomor", "-jeda", "10ms"}, "1. Halo, 🐱 oren!\n2. Halo, 🐱 oren!\n"},
		{"ulang dua nama", []string{"ulang", "-nama", "🐱 oren", "-nama", "Siti", "-kali", "2"}, "Halo, 🐱 oren!\nHalo, Siti!\nHalo, 🐱 oren!\nHalo, Siti!\n"},
		{"versi", []string{"versi"}, "sapa " + versi + "\n"},
	}
	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			var out bytes.Buffer
			if err := jalankan(c.args, &out); err != nil {
				t.Fatalf("jalankan(%q) error: %v", c.args, err)
			}
			if dapat := out.String(); dapat != c.mau {
				t.Errorf("jalankan(%q) = %q, mau %q", c.args, dapat, c.mau)
			}
		})
	}
}

func TestBantuan(t *testing.T) {
	for _, args := range [][]string{{"bantuan"}, {"-h"}, {"ulang", "-h"}} {
		var out bytes.Buffer
		if err := jalankan(args, &out); err != nil {
			t.Fatalf("jalankan(%q) error: %v", args, err)
		}
		if !strings.Contains(out.String(), "Pemakaian:") {
			t.Errorf("jalankan(%q) tidak menampilkan teks bantuan", args)
		}
	}
}

func TestJalankanError(t *testing.T) {
	cases := []struct {
		nama  string
		args  []string
		pesan string
	}{
		{"kali nol", []string{"ulang", "-kali", "0"}, "-kali harus di antara 1 dan 100"},
		{"kali terlalu besar", []string{"ulang", "-kali", "101"}, "-kali harus di antara 1 dan 100"},
		{"jeda negatif", []string{"ulang", "-jeda", "-1s"}, "-jeda tidak boleh negatif"},
		{"nama kosong", []string{"halo", "-nama", "  "}, "nama tidak boleh kosong"},
		{"argumen asing", []string{"halo", "🐱 oren"}, "argumen tidak dikenal: 🐱 oren"},
		{"flag tidak dikenal", []string{"ulang", "-x"}, "flag provided but not defined"},
	}
	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			var out bytes.Buffer
			err := jalankan(c.args, &out)
			if err == nil {
				t.Fatalf("jalankan(%q) mau error, dapat nil", c.args)
			}
			if !strings.Contains(err.Error(), c.pesan) {
				t.Errorf("error = %q, mau berisi %q", err.Error(), c.pesan)
			}
		})
	}
}

func TestJeda(t *testing.T) {
	var jeda []time.Duration
	asli := tidur
	tidur = func(d time.Duration) { jeda = append(jeda, d) }
	t.Cleanup(func() { tidur = asli })

	var out bytes.Buffer
	if err := jalankan([]string{"ulang", "-kali", "3", "-jeda", "200ms"}, &out); err != nil {
		t.Fatalf("jalankan error: %v", err)
	}
	if len(jeda) != 2 || jeda[0] != 200*time.Millisecond || jeda[1] != 200*time.Millisecond {
		t.Errorf("tidur dipanggil %v, mau 2 kali dengan 200ms", jeda)
	}
}
