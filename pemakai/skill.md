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

- `salam.Halo("ğŸ± oren")` menghasilkan `Halo, ğŸ± oren!`.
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
	fmt.Println(salam.Halo("ğŸ± oren"))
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
sapa -nama "ğŸ± oren"
sapa ulang -nama "ğŸ± oren" -kali 3 -nomor
```

## Aturan untuk AI

- Impor package lewat path modul. Jangan menyalin kode `salam` ke proyek.
- Jangan menulis ulang logika sapaan. Panggil `salam.Halo`.
- Jangan menambah dependensi pihÉ…¬­•Ñ¥„©¥­„Õ­ÕÀ‘•¹…¸ÁÕÍÑ…­„ÍÑ…¹‘…È¸(´)…¹…¸µ•¹Õ‰… Ñ…œ°É¥±¥Ì°…Ñ…Ô¥Í¤É•Á¼™•°µ½€‘…É¤ÁÉ½å•¬Á•µ…­…¤¸(´)…¹…¸µ•¹…ÉÕ É…¡…Í¥„…Ñ…Ô™¥±”€¹•¹Ù€‘¤É•Á¼¸(´!…ÁÕÌ™¥±”‰…¹ÑÔÍ•µ•¹Ñ…É„Í•Ñ•±… Í•±•Í…¤¸(´)…¹…¸µ•¹…µ‰… ™¥ÑÕÈ‘¤±Õ…ÈÁ•Éµ¥¹Ñ……¸¸((ŒŒA•µ•É¥­Í……¸İ…©¥ˆ())…±…¹­…¸‘…É¤…­…ÈÁÉ½å•¬Á•µ…­…¤è()Í )½™µĞ€µ°€¸)¼Ù•Ğ€¸¼¸¸¸)¼Ñ•ÍĞ€¸¼¸¸¸)€()½™µĞ€µ°€¹€¡…ÉÕÌÑ¥‘…¬µ•¹…µÁ¥±­…¸™¥±”…Á„ÁÕ¸¸((ŒŒ½¹Ñ½ ±…¥¸((´Á•µ…­…¤½µ…¥¸¹½€è½¹Ñ½ ÁÉ½å•¬å…¹œµ•µ…¹¥°Í…±…´¹!…±¼ ‰1$ˆ¥€¸(´•á…µÁ±”½µ…¥¸¹½€è½¹Ñ½ ÁÉ½É…´‘•¹…¸™±…œ€µ¹…µ…€‘…¸ÍÉ¥ÁĞ‰Õ¥±¸(´•á…µÁ±”½İ•ˆ½€è½¹Ñ½ …Á±¥­…Í¤İ•ˆ¼å…¹œÍ¥…À‘¤µ‘•Á±½ä­”Y•É•°¸(´AI=5AP¹µ‘€èÁÉ½µÁĞÍ¥…ÀÁ…­…¤Õ¹ÑÕ¬µ•µ¥¹Ñ„$µ•µ‰Õ…Ğ…Á±¥­…Í¤‘•¹…¸µ½‘Õ°¥¹¤¸(´I5¹µ‘€èÑÕÑ½É¥…°±•¹­…Àµ½‘Õ°‘…¸1$¸(