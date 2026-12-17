// Command web adalah contoh aplikasi web yang memakai modul salam
// dan siap di-deploy ke Vercel.
package main

import (
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/ninofelino12/fel-go/salam"
)

var halaman = template.Must(template.New("halaman").Parse(`<!doctype html>
<html lang="id">
<head><meta charset="utf-8"><title>Sapa</title></head>
<body>
  <h1>{{.Sapaan}}</h1>
  <form method="get" action="/">
    <input name="nama" value="{{.Nama}}" placeholder="Nama">
    <button>Coba</button>
  </form>
</body>
</html>`))

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		nama := r.URL.Query().Get("nama")
		data := struct {
			Sapaan string
			Nama   string
		}{
			Sapaan: salam.Halo(nama),
			Nama:   nama,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := halaman.Execute(w, data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
