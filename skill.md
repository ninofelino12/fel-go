# Skill: Repo `fel-go`

Dokumen ini membantu AI memahami repo `ninofelino12/fel-go` sebelum membaca, mengubah, atau menjalankan kode.

## Ringkasan repo

- Repo publik: <https://github.com/ninofelino12/fel-go>
- Branch utama: `main`
- Bahasa: Go
- Lisensi: MIT
- Tujuan: tutorial membuat modul Go `salam` dan program CLI `sapa`, modul `neon` untuk akses database Neon, lalu memakai modul itu dari proyek lain.
- Modul utama: `github.com/ninofelino12/fel-go/salam` (tag `salam/v1.0.0`) dan `github.com/ninofelino12/fel-go/neon` (tag `neon/v1.0.0` setelah rilis).

## Struktur penting

```text
fel-go/
├── .github/workflows/ci.yml    # CI GitHub Actions
├── LICENSE                     # lisensi MIT
├── PROMPT.md                   # prompt membuat aplikasi dengan modul ini
├── README.md                   # tutorial lengkap
├── skill.md                    # panduan repo untuk AI
├── salam/                      # modul utama
│   ├── go.mod
│   ├── salam.go                # package pustaka
│   ├── salam_test.go
│   └── cmd/sapa/               # program CLI
│       ├── main.go
│       └── main_test.go
├── neon/                       # modul akses database Neon
│   ├── go.mod
│   ├── neon.go                 # package akses Neon
│   └── neon_test.go
├── example/                    # contoh modul pemakai dengan salam v1.0.0
│   ├── build.sh
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   └── web/                    # contoh aplikasi web untuk Vercel
│       ├── go.mod
│       ├── go.sum
│       ├── main.go
│       └── vercel.json
└── pemakai/                    # contoh proyek dengan replace ke ../salam
    ├── go.mod
    ├── main.go
    └── skill.md                # panduan pemakai modul untuk AI
```

Setiap folder `salam/`, `neon/`, `example/`, `example/web/`, dan `pemakai/` adalah modul Go terpisah dengan `go.mod` sendiri.

## API dan CLI

- Package `salam` ada di `salam/salam.go`.
- Fungsi utama: `salam.Halo(nama string) string`.
- `salam.Halo("🐱 oren")` menghasilkan `Halo, 🐱 oren!`.
- Nama kosong atau hanya spasi menjadi `dunia`; spasi di awal dan akhir nama dihapus.
- CLI `sapa` ada di `salam/cmd/sapa/main.go`.
- Subcommand `sapa`: `halo`, `ulang`, `versi`, `bantuan`.
- Flag `sapa` antara lain: `-nama`, `-kapital`, `-kali`, `-jeda`, `-nomor`.
- Versi CLI saat ini: `1.0.0`.
- `pemakai/main.go` mengimpor modul lewat `replace` lokal ke `../salam`.
- `example/main.go` mengimpor `github.com/ninofelino12/fel-go/salam v1.0.0` dan punya script build.
- `example/web/` adalah contoh aplikasi web Go untuk Vercel. `go.mod` ada di akar folder itu, preset `framework` di `vercel.json` adalah `go`, dan server mendengarkan `PORT` dari environment. Saat deploy, Root Directory di Vercel diarahkan ke `example/web`.
- Modul `neon` ada di `neon/neon.go` dengan package `neon`.
- `neon.Buka(neon.Opsi{Koneksi: ...})` membuat `Client` dengan endpoint `https://<host>/sql`; `neon.BukaDariEnv()` membaca environment `DATABASE_URL`.
- `(*neon.Client).Query(ctx, sql, params...)` menjalankan satu kueri, `(*neon.Client).Transaksi(ctx, kueri...)` menjalankan batch transaksi, dan `(*neon.Client).Tutup()` menutup koneksi HTTP.
- `neon.Hasil` berisi `Perintah`, `Kolom`, `Baris`, dan `Jumlah`; angka di `Baris` bertipe `json.Number`.
- Galat database memakai tipe `*neon.GalatDB` dengan field `Status`, `Kode`, `Pesan`, `Detail`, dan `Saran`.
- Package `neon` hanya memakai pustaka standar Go dan memakai SQL over HTTP Neon (tanpa driver PostgreSQL).

## Aturan kerja

- Gunakan hanya pustaka standar Go di package `salam` dan `neon`. Jangan tambah dependensi pihak ketiga.
- Jangan menyalin package `salam` ke proyek lain; impor lewat path modul.
- Untuk modul di subfolder, tag rilis wajib memakai awalan folder, misalnya `salam/v1.0.0` atau `neon/v1.0.0`, bukan `v1.0.0`.
- Jangan pindahkan tag `salam/v1.0.0` yang sudah ada tanpa permintaan jelas.
- Blok kode di README harus sesuai dengan file nyata. Jika kode diubah, perbarui blok README yang terkait.
- Pohon direktori di README harus sesuai dengan isi repo saat ini.
- Jangan menyimpan rahasia atau file `.env` di repo.
- Hapus file bantu sementara sebelum menyelesaikan pekerjaan.
- Jangan menambah fitur, file, atau perubahan di luar permintaan.

## Pemeriksaan wajib

Jalankan pemeriksaan ini dari akar repo:

```sh
gofmt -l salam neon pemakai example
```

Hasilnya harus kosong. Lalu jalankan per modul:

```sh
cd salam
go vet ./...
go test -count=1 ./...
go run ./cmd/sapa -nama "🐱 oren"
```

```sh
cd neon
go vet ./...
go test -count=1 ./...
```

```sh
cd pemakai
go vet ./...
go test -count=1 ./...
go run .
```

```sh
cd example
go vet ./...
go test -count=1 ./...
./build.sh
./dist/contoh-salam -nama "🐱 oren"
```

```sh
cd example/web
go vet ./...
go test -count=1 ./...
```

CI di `.github/workflows/ci.yml` menjalankan `gofmt`, `go vet`, `go test` untuk `salam`, `neon`, `pemakai`, `example`, dan `example/web`, lalu `./build.sh` untuk folder `example`.

## Kontak dengan GitHub

- Workflow CI berjalan pada `push` dan `pull_request`.
- Hasil CI bisa dilihat di tab **Actions** repo.
- Jangan membuat release, memindahkan tag, atau mengubah pengaturan remote tanpa permintaan pengguna.
