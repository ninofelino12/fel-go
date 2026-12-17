# Prompt: Membuat Aplikasi dengan Modul `salam`

Salin prompt di bawah ini ke AI coding assistant. Ganti bagian dalam `[...]` sebelum mengirim.

---

Buat aplikasi Go baru di folder `[nama-aplikasi]` dengan nama modul `contoh.com/[nama-aplikasi]`.

## Kebutuhan aplikasi

[Tuliskan aplikasi yang ingin dibuat, penggunanya, dan fitur utamanya.]

## Modul yang wajib dipakai

- Path modul: `github.com/ninofelino12/fel-go/salam`
- Versi: `v1.0.0` atau `@latest`
- Package: `salam`
- Fungsi: `salam.Halo(nama string) string`
- Perilaku: `salam.Halo("🐱 oren")` menghasilkan `Halo, 🐱 oren!`. Nama kosong menjadi `dunia`, dan spasi di awal atau akhir nama dihapus.
- Jika perlu program CLI siap pakai, modul ini juga punya `sapa` di `github.com/ninofelino12/fel-go/salam/cmd/sapa`.
- Ambil modul dengan `go get github.com/ninofelino12/fel-go/salam@latest` atau `go get github.com/ninofelino12/fel-go/salam@v1.0.0`.

Contoh impor:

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

## Ketentuan teknis

- Gunakan Go 1.22 atau lebih baru.
- Gunakan hanya pustaka standar Go. Jangan tambah dependensi pihak ketiga.
- Jangan menyalin package `salam` ke proyek. Impor package itu dari modul.
- Jika aplikasi butuh sapaan, panggil `salam.Halo`. Jangan tulis ulang logika sapaan.
- Buat tes untuk logika utama aplikasi, termasuk pemakaian `salam.Halo`.
- Kode harus lolos `gofmt`, `go vet`, dan `go test`.

## Yang harus dikerjakan

1. Jelaskan struktur file yang akan dibuat.
2. Buat `go.mod` dan kode aplikasi.
3. Buat tes.
4. Jalankan `go mod tidy`, `gofmt -l .`, `go vet ./...`, dan `go test ./...`.
5. Tampilkan file lengkap dan cara menjalankan aplikasi.

## Kriteria selesai

- Aplikasi memakai `github.com/ninofelino12/fel-go/salam` dan tidak menyalin kodenya.
- `go test ./...` lulus.
- `gofmt -l .` tidak menampilkan file apa pun.
- `go vet ./...` tidak menampilkan masalah.
- Perintah untuk menjalankan aplikasi dan contoh hasilnya ditulis dengan jelas.
