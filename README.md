# Tutorial: Membuat Modul Go untuk Dipakai lewat Go CLI

Tutorial ini membuat modul Go berisi satu package pustaka (`salam`) dan satu program CLI (`sapa`). Program `sapa` punya subcommand (`halo`, `ulang`, `versi`, `bantuan`) dan flag seperti `-nama`, `-kali`, `-jeda`, `-nomor`, dan `-kapital`. Setelah itu, modul dipakai dari proyek lain, lalu dipasang dengan perintah `go install`.

Semua kode di folder ini sudah dijalankan dengan Go 1.23.4 di Linux.

## Isi folder

```text
fel-go/
├── .github/
│   └── workflows/
│       └── ci.yml              # workflow CI GitHub Actions
├── LICENSE                     # lisensi MIT
├── PROMPT.md                   # prompt membuat aplikasi
├── README.md                   # tutorial ini
├── skill.md                    # panduan repo untuk AI
├── salam/                      # contoh modul
│   ├── go.mod
│   ├── salam.go                # package pustaka
│   ├── salam_test.go           # tes package pustaka
│   └── cmd/sapa/
│       ├── main.go             # program CLI
│       └── main_test.go        # tes program CLI
├── neon/                       # modul akses database Neon
│   ├── go.mod
│   ├── neon.go                 # package akses Neon
│   └── neon_test.go            # tes package akses Neon
├── example/                    # contoh program yang memakai modul
│   ├── build.sh                # script build
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   └── web/                    # contoh aplikasi web untuk Vercel
│       ├── go.mod
│       ├── go.sum
│       ├── main.go
│       └── vercel.json
└── pemakai/                    # contoh proyek yang memakai modul
    ├── go.mod
    ├── main.go
    └── skill.md                # panduan pemakai modul untuk AI
```

## Lisensi dan CI

Repo ini memakai lisensi MIT. Teks lengkapnya ada di file `LICENSE`. Anda boleh memakai, mengubah, dan membagikan kode ini selama teks lisensi tetap disertakan.

Workflow GitHub Actions ada di `.github/workflows/ci.yml`. Workflow ini berjalan setiap ada push atau pull request, lalu menjalankan:

- `gofmt -l salam neon pemakai example` untuk memeriksa format kode;
- `go vet ./...` dan `go test ./...` di folder `salam`;
- `go vet ./...` dan `go test ./...` di folder `neon`;
- `go vet ./...` dan `go test ./...` di folder `pemakai`;
- `go vet ./...` dan `go test ./...` di folder `example`;
- `go vet ./...` dan `go test ./...` di folder `example/web`;
- `./build.sh` di folder `example` untuk memastikan script build berjalan.

Hasil pemeriksaan bisa dilihat di tab **Actions** pada halaman GitHub repo.

## Prasyarat

1. Pasang Go dari <https://go.dev/dl/>. Pilih versi 1.22 atau lebih baru.
2. Buka terminal, lalu periksa pemasangan:

```sh
go version
```

Perintah di atas harus menampilkan nomor versi, misalnya `go version go1.23.4 linux/amd64`.

## Istilah singkat

- **Modul** adalah kumpulan package Go yang punya satu file `go.mod`. Nama modul menjadi awalan path import.
- **Package** adalah folder berisi file `.go` dengan nama package yang sama.
- **`go.mod`** mencatat nama modul, versi Go, dan modul lain yang dipakai.
- **`go.sum`** mencatat checksum modul lain. File ini dibuat otomatis.
- **Subcommand** adalah kata setelah nama program yang memilih perintah, misalnya `ulang` pada `sapa ulang`.
- **Flag** adalah opsi berawalan tanda minus, misalnya `-kali 3` atau `-kapital`.

Semua perintah di bawah dijalankan di terminal. Di Windows, gunakan PowerShell atau Git Bash.

## Langkah 1: Buat modul

```sh
mkdir salam
cd salam
go mod init github.com/ninofelino12/fel-go/salam
```

`go mod init` membuat file `go.mod`:

```go
module github.com/ninofelino12/fel-go/salam

go 1.22
```

Path modul mengikuti lokasi `go.mod` di repositori. Di repo `github.com/ninofelino12/fel-go`, `go.mod` ada di folder `salam`, jadi nama modulnya `github.com/ninofelino12/fel-go/salam`. Jika `go.mod` ada di akar repo, nama modulnya cukup path repo, misalnya `github.com/namaanda/salam`. Nama modul harus unik karena dipakai saat orang lain mengimpor package Anda.

## Langkah 2: Tulis package pustaka dan tes

Buat file `salam.go`:

```go
// Package salam menyediakan sapaan sederhana dalam bahasa Indonesia.
package salam

import "strings"

// Halo mengembalikan sapaan untuk nama yang diberikan.
// Jika nama kosong, fungsi ini memakai "dunia".
func Halo(nama string) string {
	nama = strings.TrimSpace(nama)
	if nama == "" {
		nama = "dunia"
	}
	return "Halo, " + nama + "!"
}
```

Aturan penting:

- Nama package sama dengan nama folder: `salam`.
- Komentar `// Package salam ...` menjadi dokumentasi package.
- Fungsi yang dipakai package lain harus diawali huruf besar: `Halo`.
- Nama yang diawali huruf kecil hanya bisa dipakai di dalam package itu sendiri.

Buat file `salam_test.go`:

```go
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
```

Jalankan tes, pemeriksa format, dan pemeriksa kode:

```sh
gofmt -l .
go vet ./...
go test ./...
```

Hasil yang diharapkan:

```text
ok  	github.com/ninofelino12/fel-go/salam	0.003s
```

`gofmt -l .` tidak menampilkan apa pun. Artinya semua file sudah rapi.

Lihat dokumentasi package dari terminal:

```sh
go doc .
```

## Langkah 3: Buat program CLI dengan subcommand dan flag

Satu modul bisa berisi package pustaka dan program CLI sekaligus. Taruh program CLI di folder `cmd/<nama>`.

Program `sapa` punya subcommand berikut:

| Perintah | Fungsi |
| --- | --- |
| `sapa halo` | Cetak sapaan. Ini subcommand bawaan, jadi `sapa` saja sama dengan `sapa halo`. |
| `sapa ulang` | Cetak sapaan beberapa kali, dengan pengaturan `-kali`, `-jeda`, dan `-nomor`. |
| `sapa versi` | Cetak versi program. |
| `sapa bantuan` | Cetak teks bantuan. `sapa -h` juga menampilkan teks yang sama. |

Flag yang tersedia:

| Flag | Tipe | Berlaku di | Fungsi |
| --- | --- | --- | --- |
| `-nama` | string, boleh diulang | `halo`, `ulang` | Nama yang disapa. Tanpa flag ini, nama menjadi `dunia`. |
| `-kapital` | bool | `halo`, `ulang` | Tulis sapaan dengan huruf kapital. |
| `-kali` | int | `ulang` | Jumlah pengulangan, 1 sampai 100. Bawaan 3. |
| `-jeda` | duration | `ulang` | Jeda antar sapaan, misalnya `200ms` atau `1s`. Bawaan 0. |
| `-nomor` | bool | `ulang` | Beri nomor pada setiap sapaan. |

Buat file `cmd/sapa/main.go`:

```go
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
```

Cara kerja:

- `main` memanggil `jalankan`, lalu menampilkan error ke `stderr` dengan kode keluar 1 bila ada error.
- `jalankan(args, out)` memilih subcommand dari `args[0]`. `args` tidak berisi nama program. `out` adalah tujuan keluaran, sehingga mudah diuji dengan `bytes.Buffer`.
- Bila `args[0]` bukan subcommand, program memakai `halo`. Jadi `sapa -nama "🐱 oren"` tetap berjalan.
- Setiap subcommand punya `flag.FlagSet` sendiri dari `flag.NewFlagSet`. Setelan `ContinueOnError` membuat `Parse` mengembalikan error, bukan menghentikan program.
- `fs.SetOutput(io.Discard)` mematikan pesan bawaan package `flag`. Program menampilkan pesan error dan bantuan sendiri.
- `daftarNama` adalah tipe khusus yang memenuhi antarmuka `flag.Value` (`String` dan `Set`). Flag `-nama` jadi bisa diulang: `-nama "🐱 oren" -nama Siti`. Nilai kosong ditolak lewat `Set`.
- `fs.Duration` dipakai untuk `-jeda`. Nilai ditulis seperti `200ms` atau `1s`. Nilai negatif ditolak.
- Nilai `-kali` diperiksa manual: harus 1 sampai 100.
- `nomor` adalah flag bool. Flag bool tidak perlu nilai: cukup `-nomor`, bukan `-nomor=true`.
- Variabel `tidur` dipakai untuk menunggu jeda. Tes bisa menggantinya agar tidak menunggu sungguhan.
- `tulisBantuan` menampilkan daftar perintah dan flag.

Aturan penting:

- Program CLI selalu memakai `package main` dan fungsi `main`.
- Program CLI mengimpor package pustaka dengan path modul: `github.com/ninofelino12/fel-go/salam`.
- Folder program CLI boleh bernama apa saja. Konvensi yang umum adalah `cmd/<nama-program>`.
- Tulis flag setelah nama program atau setelah subcommand, misalnya `sapa -nama "🐱 oren"` atau `sapa ulang -kali 3 -nama "🐱 oren"`. Jangan menaruh flag sebelum subcommand: `sapa -kali 3 ulang` salah.

Coba jalankan tanpa membuat file biner:

```sh
go run ./cmd/sapa -nama "🐱 oren"
go run ./cmd/sapa halo -nama "🐱 oren" -nama Siti
go run ./cmd/sapa ulang -kali 3
go run ./cmd/sapa ulang -nama "🐱 oren" -kali 3 -nomor -jeda 200ms
go run ./cmd/sapa ulang -nama "🐱 oren" -kapital -kali 1
go run ./cmd/sapa versi
go run ./cmd/sapa bantuan
```

Hasil:

```text
Halo, 🐱 oren!
Halo, 🐱 oren!
Halo, Siti!
Halo, dunia!
Halo, dunia!
Halo, dunia!
1. Halo, 🐱 oren!
2. Halo, 🐱 oren!
3. Halo, 🐱 oren!
HALO, 🐱 OREN!
sapa 1.0.0
Pemakaian:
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
```

Bila dua nama diberi, setiap putaran menyapa kedua nama secara berurutan. Contoh: `sapa ulang -nama "🐱 oren" -nama Siti -kali 2` menghasilkan `Halo, 🐱 oren!`, `Halo, Siti!`, lalu dua baris yang sama lagi. Dengan `-nomor`, nomor yang tampil adalah nomor putaran.

Nilai yang salah ditolak dengan pesan yang jelas:

```sh
go run ./cmd/sapa ulang -kali 0
```

Keluaran di `stderr`:

```text
sapa: -kali harus di antara 1 dan 100, bukan 0
exit status 1
```

Baris `exit status 1` berasal dari `go run`. File biner `sapa` hanya menampilkan baris pertama.

### Tes untuk program CLI

Buat file `cmd/sapa/main_test.go`:

```go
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
```

Tes di file itu memeriksa:

- perintah bawaan, subcommand `halo`, `ulang`, `versi`, dan bantuan;
- flag `-nama` yang diulang, `-kapital`, `-kali`, `-nomor`, dan `-jeda`;
- pesan error untuk `-kali 0`, `-kali 101`, `-jeda -1s`, nama kosong, argumen asing, dan flag yang tidak ada;
- jumlah pemanggilan `tidur` untuk `-jeda`.

Karena `tidur` diganti di tes, tes tidak menunggu sungguhan.

Jalankan semua tes di modul:

```sh
go test ./...
```

Hasil yang diharapkan:

```text
ok  	github.com/ninofelino12/fel-go/salam	0.003s
ok  	github.com/ninofelino12/fel-go/salam/cmd/sapa	0.003s
```

## Langkah 4: Build dan pasang dengan `go install`

Buat file biner:

```sh
go build -o sapa ./cmd/sapa
./sapa -nama "🐱 oren"
./sapa ulang -kali 3 -nomor
```

Hasil:

```text
Halo, 🐱 oren!
1. Halo, dunia!
2. Halo, dunia!
3. Halo, dunia!
```

Di Windows, nama file biner otomatis menjadi `sapa.exe`.

Pasang ke folder biner Go (`GOBIN`, atau `GOPATH/bin` bila `GOBIN` kosong):

```sh
go install ./cmd/sapa
```

Setelah dipasang, subcommand dan flag dipakai dengan cara yang sama:

```sh
sapa ulang -nama "🐱 oren" -kali 3
```

Periksa lokasi folder biner:

```sh
go env GOBIN GOPATH
```

Jika `GOBIN` kosong, file biner ada di `<GOPATH>/bin`. Pastikan folder itu ada di `PATH` agar perintah `sapa` bisa dipanggil dari mana saja.

## Langkah 5: Pakai modul dari proyek lain

### 5a. Pakai dari folder lokal dengan `replace`

Cara ini cocok saat modul belum diunggah ke repositori. Contohnya ada di folder `pemakai`.

Buat proyek baru:

```sh
mkdir pemakai
cd pemakai
go mod init contoh.com/pemakai
```

Tambahkan modul `salam` ke `go.mod` dengan direktif `replace`:

```sh
go mod edit -require=github.com/ninofelino12/fel-go/salam@v0.0.0
go mod edit -replace=github.com/ninofelino12/fel-go/salam=../salam
```

Buat file `main.go`:

```go
package main

import (
	"fmt"

	"github.com/ninofelino12/fel-go/salam"
)

func main() {
	fmt.Println(salam.Halo("CLI"))
}
```

Rapikan dependensi, lalu jalankan:

```sh
go mod tidy
go run .
```

Hasil:

```text
Halo, CLI!
```

Direktif `replace` hanya berlaku untuk pengembangan lokal. Hapus direktif itu sebelum modul dipublikasikan atau diunggah ke repositori lain.

### 5b. Pakai dari repositori dengan `go get`

Setelah modul diunggah ke repositori publik, pengguna cukup menjalankan:

```sh
go get github.com/ninofelino12/fel-go/salam@latest
```

Lalu impor di kode:

```go
import "github.com/ninofelino12/fel-go/salam"
```

Untuk memakai versi tertentu:

```sh
go get github.com/ninofelino12/fel-go/salam@v1.0.0
```

Perintah lain yang berguna:

| Perintah | Fungsi |
| --- | --- |
| `go mod tidy` | Tambah dependensi yang dipakai, hapus yang tidak dipakai. |
| `go mod download` | Unduh semua modul ke cache lokal. |
| `go mod vendor` | Salin dependensi ke folder `vendor` milik proyek. |
| `go list -m -versions <modul>` | Lihat semua versi yang tersedia. |
| `go mod why <modul>` | Lihat alasan sebuah modul dipakai. |

## Langkah 6: Publikasikan modul

1. Buat repositori Git. `go.mod` boleh berada di akar repositori atau di subfolder.
2. Isi nama modul dengan path repositori ditambah lokasi folder `go.mod`. Di repo ini, `go.mod` ada di folder `salam`, jadi nama modulnya `github.com/ninofelino12/fel-go/salam`.
3. Perbarui path import di `cmd/sapa/main.go` dan di proyek pemakai.
4. Commit semua file, lalu beri tag versi. Untuk modul di subfolder, nama tag memakai awalan folder modul:

```sh
git tag salam/v1.0.0
git push origin main --tags
```

Jika `go.mod` berada di akar repositori, tag cukup `v1.0.0`.

Aturan versi (semantic versioning):

- `v1.0.0` untuk rilis pertama.
- `v1.1.0` untuk fitur baru yang kompatibel.
- `v2.0.0` untuk perubahan yang merusak kode lama. Untuk versi 2 ke atas, nama modul harus diakhiri `/v2`, misalnya `github.com/namaanda/salam/v2`.
- Versi di bawah `v1` (seperti `v0.1.0`) masih dianggap belum stabil.

Setelah tag diunggah, pengguna bisa memasang CLI langsung dari repositori:

```sh
go install github.com/ninofelino12/fel-go/salam/cmd/sapa@latest
```

File biner `sapa` masuk ke folder `GOBIN` atau `GOPATH/bin`. Perintah `go install ...@latest` membangun program dari kode sumber di repositori, jadi repositori harus bisa diakses publik atau pengguna harus punya akses ke repositori itu.

## Contoh aplikasi web untuk Vercel

Folder `example/web` berisi contoh aplikasi web Go yang memakai `salam` dan siap di-deploy ke Vercel. Folder ini adalah modul Go terpisah dengan `go.mod` sendiri di akar folder, karena Vercel membaca `go.mod` di akar proyek yang di-deploy.

Isi folder `example/web`:

- `go.mod` dan `go.sum`: modul `github.com/ninofelino12/fel-go/example/web` dengan dependensi `github.com/ninofelino12/fel-go/salam v1.0.0`. Versi Go di `go.mod` adalah `1.25` agar sesuai dengan versi yang didukung Vercel.
- `main.go`: server `net/http` yang menampilkan halaman sapaan. Nama diambil dari query `nama`, lalu `salam.Halo` dipanggil. Server mendengarkan `PORT` dari environment.
- `vercel.json`: mengatur preset `framework` ke `go`.

Coba di lokal:

```sh
cd example/web
go run .
```

Buka `http://localhost:3000/?nama=Andi` untuk melihat `Halo, Andi!`. Tanpa query `nama`, halaman menampilkan `Halo, dunia!`.

Deploy ke Vercel:

1. Push repo ini ke GitHub.
2. Di Vercel, impor repo tersebut.
3. Setel **Root Directory** ke `example/web`.
4. Deploy.

Atau lewat CLI dari folder `example/web`:

```sh
npx vercel
npx vercel --prod
```

Catatan: Vercel menjalankan kode sebagai fungsi serverless. Server bisa tidur saat tidak ada permintaan, dan memori tidak bertahan antar permintaan.

## Modul `neon` untuk akses database Neon

Folder `neon` berisi modul Go terpisah untuk mengakses database [Neon](https://neon.com) lewat SQL over HTTP. Modul ini hanya memakai pustaka standar Go dan tidak butuh driver PostgreSQL. Cara ini cocok untuk aplikasi serverless, termasuk Vercel Functions, karena setiap kueri dikirim lewat HTTPS ke endpoint `https://<host>/sql`.

Isi folder `neon`:

- `go.mod`: modul `github.com/ninofelino12/fel-go/neon` dengan Go 1.22.
- `neon.go`: package `neon` dengan tipe `Client`, `Opsi`, `Kueri`, `Hasil`, dan `GalatDB`.
- `neon_test.go`: tes dengan server `httptest`, tanpa koneksi sungguhan ke Neon.

Fungsi utama package `neon`:

| Fungsi | Kegunaan |
| --- | --- |
| `neon.Buka(Opsi)` | Membuat `Client` dari connection string Neon. `Alamat` dan `HTTP` di `Opsi` boleh kosong. Jika `Alamat` kosong, endpoint menjadi `https://<host>/sql`. |
| `neon.BukaDariEnv()` | Membuat `Client` dari environment `DATABASE_URL`. |
| `(*Client).Query(ctx, sql, params...)` | Menjalankan satu kueri. Placeholder memakai `$1`, `$2`, dan seterusnya. Hasil berisi `Perintah`, `Kolom`, `Baris`, dan `Jumlah`. |
| `(*Client).Transaksi(ctx, kueri...)` | Menjalankan beberapa `Kueri` sekaligus dalam satu transaksi atomik. Mengembalikan satu `Hasil` untuk tiap kueri. |
| `(*Client).Tutup()` | Menutup koneksi HTTP yang menganggur. |

Catatan pemakaian:

- Ambil connection string dari dashboard Neon. Bentuknya `postgresql://user:password@host/neondb?sslmode=require`. Jangan simpan connection string di repo; pakai environment `DATABASE_URL`.
- Nilai di `Hasil.Baris` mengikuti konversi JSON Neon: angka menjadi `json.Number`, teks menjadi `string`, boolean menjadi `bool`, dan `NULL` menjadi `nil`. Tipe lain dikirim sebagai teks.
- Galat database dikembalikan sebagai `*neon.GalatDB` berisi `Status`, `Kode`, `Pesan`, `Detail`, dan `Saran`. Periksa dengan `errors.As`.
- Batas ukuran permintaan dan respons dari Neon adalah 64 MB. `Query` dan `Transaksi` tidak melakukan percobaan ulang otomatis.

Proyek lain bisa memakai modul ini dengan `replace` lokal seperti pola di folder `pemakai`, atau lewat `go get` setelah tag `neon/v1.0.0` di-push:

```sh
go get github.com/ninofelino12/fel-go/neon@latest
```

Contoh isi environment saat menjalankan aplikasi:

```sh
export DATABASE_URL="postgresql://user:password@ep-xxx.region.aws.neon.tech/neondb?sslmode=require"
```

Dokumentasi lengkap API bisa dilihat dari terminal di folder `neon`:

```sh
go doc .
```

## Ringkasan alur kerja

```sh
# Di folder modul
go mod init github.com/ninofelino12/fel-go/salam       # 1. buat modul
# tulis package, tes, dan cmd/sapa
gofmt -l .                         # 2. cek format
go vet ./...                       #    cek kode
go test ./...                      #    jalankan tes pustaka dan CLI
go run ./cmd/sapa ulang -kali 3    # 3. coba CLI
go install ./cmd/sapa              # 4. pasang CLI

# Di folder proyek pemakai
go get github.com/ninofelino12/fel-go/salam@latest     # 5. ambil modul
go mod tidy
```

## Masalah umum

| Pesan atau gejala | Penyebab dan solusi |
| --- | --- |
| `go: command not found` | Go belum terpasang atau folder `bin` Go belum ada di `PATH`. Pasang ulang Go, lalu buka terminal baru. |
| `no required module provides package ...` | Path import salah atau modul belum ditambahkan. Jalankan `go mod tidy`. |
| `missing go.sum entry` | Jalankan `go mod tidy` atau `go mod download`. |
| `cannot find module` saat `go get` | Nama modul tidak cocok dengan path repositori, atau repositori tidak publik. |
| `sapa: command not found` setelah `go install` | Folder `GOBIN` atau `GOPATH/bin` belum ada di `PATH`. |
| `is not in std` atau `package ... is not in GOROOT` | Program berada di luar modul. Jalankan `go mod init` di folder proyek, atau pindah ke folder yang berisi `go.mod`. |
| `go install ...@latest` gagal karena versi | Pastikan tag versi sudah di-push dan sesuai aturan semver. Untuk modul di subfolder, tag harus memakai awalan folder, misalnya `salam/v1.0.0`. |
| `flag provided but not defined: -x` | Flag tidak ada di subcommand itu, atau flag ditulis sebelum subcommand. Jalankan `sapa bantuan`, lalu tulis flag setelah subcommand. |
| `argumen tidak dikenal: 🐱 oren` | Nama harus lewat flag: `sapa halo -nama "🐱 oren"`. |
| `-kali harus di antara 1 dan 100` | Nilai `-kali` di luar batas. Pakai angka 1 sampai 100. |

## Referensi

- Dokumentasi modul Go: <https://go.dev/doc/modules>
- Mengelola dependensi: <https://go.dev/doc/modules/managing-dependencies>
- Publikasi modul: <https://go.dev/doc/modules/publishing>
- Perintah `go install`: <https://go.dev/ref/mod#go-install>
- Package `flag`: <https://pkg.go.dev/flag>
