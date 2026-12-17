// Command sapa mencetak sapaan dari argumen baris perintah.
//
// Pemakaian:
//
//	sapa [halo] [-nama "🐱 oren"] [-kapital]
//	sapa ulang [-nama "🐱 oren"] [-kali 3] [-jeda 200ms] [-nomor] [-kapital]
//	sapa versi
//	sapa bantuan
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/ninofelino12/fel-go/salam"
)

// versi adalah versi program sapa.
const versi = "1.0.0"

// tidur dipakai untuk menunggu jeda. Tes bisa menggantinya agar tidak menunggu.
var tidur = time.Sleep

// daftarNama adalah flag yang bisa diulang, misalnya -nama "🐱 oren" -nama Siti.
type daftarNama []string

func (d *daftarNama) String() string { return strings.Join(*d, ", ") }

func (d *daftarNama) Set(nilai string) error {
	nilai = strings.TrimSpace(nilai)
	if nilai == "" {
		return errors.New("nama tidak boleh kosong")
	}
	*d = append(*d, nilai)
	return nil
}

func main() {
	if err := jalankan(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sapa:", err)
		os.Exit(1)
	}
}

// jalankan menjalankan satu perintah sapa. args tidak termasuk nama program.
func jalankan(args []string, out io.Writer) error {
	if len(args) == 0 {
		return jalankanHalo(nil, out)
	}
	switch args[0] {
	case "halo":
		return jalankanHalo(args[1:], out)
	case "ulang":
		return jalankanUlang(args[1:], out)
	case "versi":
		fmt.Fprintln(out, "sapa", versi)
		return nil
	case "bantuan", "help", "-h", "-help", "--help":
		tulisBantuan(out)
		return nil
	}
	return jalankanHalo(args, out)
}

func jalankanHalo(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("sapa halo", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var nama daftarNama
	kapital := fs.Bool("kapital", false, "tulis sapaan dengan huruf kapital")
	fs.Var(&nama, "nama", "nama yang akan disapa; boleh diulang")

	if err := fs.Parse(args); err != nil {
		return tanganiErrorParse(fs, err, out)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("argumen tidak dikenal: %s", fs.Arg(0))
	}
	tulisSapaan(out, nama, *kapital)
	return nil
}

func jalankanUlang(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("sapa ulang", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var nama daftarNama
	kapital := fs.Bool("kapital", false, "tulis sapaan dengan huruf kapital")
	kali := fs.Int("kali", 3, "jumlah pengulangan (1-100)")
	jeda := fs.Duration("jeda", 0, "jeda antar sapaan, contoh 200ms")
	nomor := fs.Bool("nomor", false, "beri nomor pada setiap sapaan")
	fs.Var(&nama, "nama", "nama yang akan disapa; boleh diulang")

	if err := fs.Parse(args); err != nil {
		return tanganiErrorParse(fs, err, out)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("argumen tidak dikenal: %s", fs.Arg(0))
	}
	if *kali < 1 || *kali > 100 {
		return fmt.Errorf("-kali harus di antara 1 dan 100, bukan %d", *kali)
	}
	if *jeda < 0 {
		return errors.New("-jeda tidak boleh negatif")
	}
	if len(nama) == 0 {
		nama = daftarNama{"dunia"}
	}

	for i := 1; i <= *kali; i++ {
		for _, n := range nama {
			baris := format(salam.Halo(n), *kapital)
			if *nomor {
				baris = fmt.Sprintf("%d. %s", i, baris)
			}
			fmt.Fprintln(out, baris)
		}
		if i < *kali && *jeda > 0 {
			tidur(*jeda)
		}
	}
	return nil
}

// tanganiErrorParse mengubah error flag. Permintaan bantuan menampilkan teks
// bantuan dan bukan error.
func tanganiErrorParse(fs *flag.FlagSet, err error, out io.Writer) error {
	if errors.Is(err, flag.ErrHelp) {
		tulisBantuan(out)
		return nil
	}
	return fmt.Errorf("%s: %w", fs.Name(), err)
}

func tulisSapaan(out io.Writer, nama daftarNama, kapital bool) {
	if len(nama) == 0 {
		fmt.Fprintln(out, format(salam.Halo(""), kapital))
		return
	}
	for _, n := range nama {
		fmt.Fprintln(out, format(salam.Halo(n), kapital))
	}
}

func format(teks string, kapital bool) string {
	if kapital {
		return strings.ToUpper(teks)
	}
	return teks
}

func tulisBantuan(out io.Writer) {
	fmt.Fprint(out, `Pemakaian:
  sapa [halo] [flag...]
  sapa ulang [flag...]
  sapa versi
  sapa bantuan

Subcommand:
  halo     cetak sapaan; ini subcommand bawaan
  ulang    cetak sapaan beberapa kali
  versi    cetak versi program
  bantuan  cetak teks bantuan ini

Flag:
  -nama string     nama yang akan disapa; boleh diulang (bawaan: dunia)
  -kapital         tulis sapaan dengan huruf kapital
  -kali int        jumlah pengulangan untuk "sapa ulang", 1-100 (bawaan 3)
  -jeda duration  jeda antar sapaan untuk "sapa ulang", contoh 200ms (bawaan 0)
  -nomor           beri nomor pada setiap sapaan untuk "sapa ulang"
`)
}
