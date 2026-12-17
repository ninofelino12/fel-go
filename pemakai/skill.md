# Skill: Memakai Modul `salam` dari Repo `fel-go`

Dokumen ini membantu AI memahami cara memakai modul `salam` dari repo <https://github.com/ninofelino12/fel-go> di proyek pemakai. Folder `pemakai` adalah contoh proyek kecil yang memakai modul ini.

## Ringkasan modul

- Repo: <https://github.com/ninofelino12/fel-go>
- Path modul: `github.com/ninofelino12/fel-go/salam`
- Versi rilis: `v1.0.0` (tag `salam/v1.0.0`), atau `@latest`
- Package: `salam`
- Fungsi: `salam.Halo(nama string) string`
- Pustaka: hanya pustaka standar Go
- Lisensi: MIT

## Cara mengambil modul

Di proyek yang sudah punya `go.mod`:

```sh
go get github.com/ninofelino12/fel-go/salam@latest
```

Untuk versi tertentu:

```sh
go get github.com/ninofelino12/fel-go/salam@v1.0.0
```

Lalu impor di kode:

```go
import "github.com/ninofelino12/fel-go/salam"
```

Jika modul belum diunggah atau sedang dikembangkan lokal, pakai `replace` ke folder `salam`:

```sh
go mod edit -require=github.com/ninofelino12/fel-go/salam@v0.0.0
go mod edit -replace=github.com/ninofelino12/fel-go/salam=../salam
```

Contoh di folder ini (`pemakai/go.mod`) memakai `replace` ke `../salam`.

## Perilaku `salam.Halo`

- `salam.Halo("🐱 oren")` menghasilkan `Halo, 🐱 oren!`.
- Nama kosong atau hanya spasi menghasilkan `Halo, dunia!`.
- Spasi di awal dan akhir nama dihapus.

Contoh pemakaian:

```go
package main

import (
	"fmt"

	"github.com/ninofelino12/fel-go/salam"
)

func main() {
	fmt.Println(salam.Halo("🐱 oren"))
}
```

## Program CLI `sapa` (opsional)

Modul ini juga punya program CLI siap pakai:

```sh
go install github.com/ninofelino12/fel-go/salam/cmd/sapa@latest
```

Subcommand: `halo` (bawaan), `ulang`, `versi`, `bantuan`.
Flag: `-nama` (boleh diulang), `-kapital`, `-kali` (1-100), `-jeda`, `-nomor`.

Contoh:

```sh
sapa -nama "🐱 oren"
sapa ulang -nama "🐱 oren" -kali 3 -nomor
```

## Aturan untuk AI

- Impor package lewat path modul. Jangan menyalin kode `salam` ke proyek.
- Jangan menulis ulang logika sapaan. Panggil `salam.Halo`.
- Jangan menambah dependensi pihak ketiga jika cukup dengan pustaka standar.
- Jangan mengubah tag, rilis, atau isi repo `fel-go` dari proyek pemakai.
- Jangan menaruh rahasia atau file `.env` di repo.
- Hapus file bantu sementara setelah selesai.
- Jangan menambah fitur di luar permintaan.

## Pemeriksaan wajib

Jalankan dari akar proyek pemakai:

```sh
gofmt -l .
go vet ./...
go test ./...
```

`gofmt -l .` harus tidak menampilkan file apa pun.

## Contoh lain

- `pemakai/main.go`: contoh proyek yang memanggil `salam.Halo("CLI")`.
- `example/main.go`: contoh program dengan flag `-nama` dan script build.
- `example/web/`: contoh aplikasi web Go yang siap di-deploy ke Vercel.
- `PROMPT.md`: prompt siap pakai untuk meminta AI membuat aplikasi dengan modul ini.
- `README.md`: tutorial lengkap modul dan CLI.
