package neon

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const koneksiUji = "postgresql://user:rahasia@ep-uji.region.aws.neon.tech/neondb?sslmode=require"

func klienUji(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := Buka(Opsi{Koneksi: koneksiUji, Alamat: srv.URL + "/sql", HTTP: srv.Client()})
	if err != nil {
		t.Fatalf("Buka error: %v", err)
	}
	return c
}

func TestBuka(t *testing.T) {
	cases := []struct {
		nama   string
		opsi   Opsi
		alamat string
		mauErr string
	}{
		{
			nama:   "postgresql",
			opsi:   Opsi{Koneksi: "postgresql://user:pass@ep-contoh.region.aws.neon.tech/neondb?sslmode=require"},
			alamat: "https://ep-contoh.region.aws.neon.tech/sql",
		},
		{
			nama:   "postgres",
			opsi:   Opsi{Koneksi: "postgres://user:pass@ep-contoh.region.aws.neon.tech/neondb"},
			alamat: "https://ep-contoh.region.aws.neon.tech/sql",
		},
		{
			nama:   "port diabaikan",
			opsi:   Opsi{Koneksi: "postgresql://user:pass@ep-contoh.region.aws.neon.tech:5432/neondb"},
			alamat: "https://ep-contoh.region.aws.neon.tech/sql",
		},
		{
			nama:   "alamat khusus",
			opsi:   Opsi{Koneksi: koneksiUji, Alamat: "http://127.0.0.1:8080/sql"},
			alamat: "http://127.0.0.1:8080/sql",
		},
		{nama: "koneksi kosong", opsi: Opsi{}, mauErr: "connection string kosong"},
		{nama: "koneksi spasi", opsi: Opsi{Koneksi: "   "}, mauErr: "connection string kosong"},
		{nama: "skema salah", opsi: Opsi{Koneksi: "mysql://user:pass@host/db"}, mauErr: "skema connection string"},
		{nama: "host kosong", opsi: Opsi{Koneksi: "postgresql:///neondb"}, mauErr: "host connection string kosong"},
		{nama: "alamat salah", opsi: Opsi{Koneksi: koneksiUji, Alamat: "bukan-url"}, mauErr: "alamat endpoint tidak valid"},
		{nama: "alamat tanpa host", opsi: Opsi{Koneksi: koneksiUji, Alamat: "https:///sql"}, mauErr: "alamat endpoint tidak valid"},
		{nama: "alamat skema salah", opsi: Opsi{Koneksi: koneksiUji, Alamat: "ftp://host/sql"}, mauErr: "alamat endpoint tidak valid"},
	}
	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			klien, err := Buka(c.opsi)
			if c.mauErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.mauErr) {
					t.Fatalf("Buka() error = %v, mau berisi %q", err, c.mauErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Buka() error: %v", err)
			}
			if klien.alamat != c.alamat {
				t.Errorf("alamat = %q, mau %q", klien.alamat, c.alamat)
			}
		})
	}
}

func TestBukaHTTPBawaan(t *testing.T) {
	klien, err := Buka(Opsi{Koneksi: koneksiUji})
	if err != nil {
		t.Fatalf("Buka() error: %v", err)
	}
	if klien.http == nil || klien.http.Timeout != BatasWaktuBawaan {
		t.Fatalf("klien HTTP bawaan tidak memakai BatasWaktuBawaan")
	}
}

func TestBukaDariEnv(t *testing.T) {
	t.Setenv(EnvKoneksi, "postgresql://user:pass@ep-env.region.aws.neon.tech/neondb")
	klien, err := BukaDariEnv()
	if err != nil {
		t.Fatalf("BukaDariEnv() error: %v", err)
	}
	if klien.alamat != "https://ep-env.region.aws.neon.tech/sql" {
		t.Errorf("alamat = %q", klien.alamat)
	}

	t.Setenv(EnvKoneksi, "")
	if _, err := BukaDariEnv(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL belum diisi") {
		t.Fatalf("BukaDariEnv() error = %v, mau error DATABASE_URL", err)
	}
}

func TestQuery(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, mau POST", r.Method)
		}
		if r.URL.Path != "/sql" {
			t.Errorf("path = %s, mau /sql", r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		if got := r.Header.Get("Neon-Connection-String"); got != koneksiUji {
			t.Errorf("Neon-Connection-String = %q", got)
		}
		if got := r.Header.Get("Neon-Array-Mode"); got != "true" {
			t.Errorf("Neon-Array-Mode = %q, mau true", got)
		}
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Query  string `json:"query"`
			Params []any  `json:"params"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			t.Errorf("body bukan JSON: %v", err)
		}
		if req.Query != "SELECT id, nama, aktif, catatan FROM pengguna WHERE id = $1" {
			t.Errorf("query = %q", req.Query)
		}
		if len(req.Params) != 1 || req.Params[0] != float64(7) {
			t.Errorf("params = %#v", req.Params)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
			"command": "SELECT",
			"fields": [{"name": "id"}, {"name": "nama"}, {"name": "aktif"}, {"name": "catatan"}],
			"rows": [[7, "🐱 oren", true, null]],
			"rowCount": 1,
			"rowAsArray": true
		}`)
	})

	hasil, err := klien.Query(context.Background(),
		"SELECT id, nama, aktif, catatan FROM pengguna WHERE id = $1", 7)
	if err != nil {
		t.Fatalf("Query() error: %v", err)
	}
	if hasil.Perintah != "SELECT" {
		t.Errorf("Perintah = %q, mau SELECT", hasil.Perintah)
	}
	if len(hasil.Kolom) != 4 || hasil.Kolom[0] != "id" || hasil.Kolom[1] != "nama" ||
		hasil.Kolom[2] != "aktif" || hasil.Kolom[3] != "catatan" {
		t.Errorf("Kolom = %v", hasil.Kolom)
	}
	if hasil.Jumlah != 1 {
		t.Errorf("Jumlah = %d, mau 1", hasil.Jumlah)
	}
	if len(hasil.Baris) != 1 || len(hasil.Baris[0]) != 4 {
		t.Fatalf("Baris = %#v", hasil.Baris)
	}
	if angka, ok := hasil.Baris[0][0].(json.Number); !ok || angka.String() != "7" {
		t.Errorf("id = %#v, mau json.Number 7", hasil.Baris[0][0])
	}
	if hasil.Baris[0][1] != "🐱 oren" {
		t.Errorf("nama = %#v", hasil.Baris[0][1])
	}
	if hasil.Baris[0][2] != true {
		t.Errorf("aktif = %#v", hasil.Baris[0][2])
	}
	if hasil.Baris[0][3] != nil {
		t.Errorf("catatan = %#v, mau nil", hasil.Baris[0][3])
	}
}

func TestQueryTanpaParams(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params *[]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("body bukan JSON: %v", err)
		}
		if req.Params == nil || len(*req.Params) != 0 {
			t.Errorf("params = %v, mau array kosong", req.Params)
		}
		io.WriteString(w, `{"command":"CREATE TABLE","fields":null,"rows":null,"rowCount":null}`)
	})

	hasil, err := klien.Query(context.Background(), "CREATE TABLE uji (id int)")
	if err != nil {
		t.Fatalf("Query() error: %v", err)
	}
	if hasil.Perintah != "CREATE TABLE" {
		t.Errorf("Perintah = %q", hasil.Perintah)
	}
	if len(hasil.Kolom) != 0 || len(hasil.Baris) != 0 {
		t.Errorf("Kolom = %v, Baris = %v, mau kosong", hasil.Kolom, hasil.Baris)
	}
	if hasil.Jumlah != 0 {
		t.Errorf("Jumlah = %d, mau 0", hasil.Jumlah)
	}
}

func TestQueryGalatDB(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{
			"message": "relation \"tidak_ada\" does not exist",
			"code": "42P01",
			"detail": "Tabel tidak ditemukan",
			"hint": "Periksa nama tabel"
		}`)
	})

	_, err := klien.Query(context.Background(), "SELECT * FROM tidak_ada")
	var galat *GalatDB
	if !errors.As(err, &galat) {
		t.Fatalf("error = %v, mau *GalatDB", err)
	}
	if galat.Status != http.StatusBadRequest {
		t.Errorf("Status = %d, mau 400", galat.Status)
	}
	if galat.Kode != "42P01" {
		t.Errorf("Kode = %q", galat.Kode)
	}
	if galat.Pesan != `relation "tidak_ada" does not exist` {
		t.Errorf("Pesan = %q", galat.Pesan)
	}
	if galat.Detail != "Tabel tidak ditemukan" || galat.Saran != "Periksa nama tabel" {
		t.Errorf("Detail = %q, Saran = %q", galat.Detail, galat.Saran)
	}
	mau := `neon: 42P01: relation "tidak_ada" does not exist (Tabel tidak ditemukan)`
	if galat.Error() != mau {
		t.Errorf("Error() = %q, mau %q", galat.Error(), mau)
	}
}

func TestQueryGalatNonJSON(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, strings.Repeat("x", 300))
	})

	_, err := klien.Query(context.Background(), "SELECT 1")
	var galat *GalatDB
	if !errors.As(err, &galat) {
		t.Fatalf("error = %v, mau *GalatDB", err)
	}
	if galat.Status != http.StatusInternalServerError {
		t.Errorf("Status = %d, mau 500", galat.Status)
	}
	if !strings.HasPrefix(galat.Pesan, "HTTP 500: xxx") {
		t.Errorf("Pesan = %q", galat.Pesan)
	}
	if !strings.HasSuffix(galat.Pesan, "...") {
		t.Errorf("Pesan tidak dipotong: %q", galat.Pesan)
	}
}

func TestQueryResponsTidakValid(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "bukan json")
	})
	_, err := klien.Query(context.Background(), "SELECT 1")
	if err == nil || !strings.Contains(err.Error(), "respons tidak valid") {
		t.Fatalf("error = %v, mau respons tidak valid", err)
	}
}

func TestQueryKueriKosong(t *testing.T) {
	dipanggil := false
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		dipanggil = true
	})
	if _, err := klien.Query(context.Background(), "  "); err == nil || !strings.Contains(err.Error(), "kueri kosong") {
		t.Fatalf("error = %v, mau kueri kosong", err)
	}
	if dipanggil {
		t.Errorf("server dipanggil padahal kueri kosong")
	}
}

func TestQueryClientNil(t *testing.T) {
	var klien *Client
	if _, err := klien.Query(context.Background(), "SELECT 1"); err == nil || !strings.Contains(err.Error(), "client nil") {
		t.Fatalf("error = %v, mau client nil", err)
	}
	if err := klien.Tutup(); err != nil {
		t.Errorf("Tutup() error: %v", err)
	}
}

func TestQueryKonteksDibatalkan(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"command":"SELECT","fields":[],"rows":[],"rowCount":0}`)
	})
	ctx, batal := context.WithCancel(context.Background())
	batal()
	_, err := klien.Query(ctx, "SELECT 1")
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, mau context.Canceled", err)
	}
}

func TestTransaksi(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Queries []struct {
				Query  string `json:"query"`
				Params []any  `json:"params"`
			} `json:"queries"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("body bukan JSON: %v", err)
		}
		if len(req.Queries) != 2 {
			t.Fatalf("jumlah kueri = %d, mau 2", len(req.Queries))
		}
		if req.Queries[0].Query != "INSERT INTO pengguna (nama) VALUES ($1) RETURNING id" {
			t.Errorf("kueri pertama = %q", req.Queries[0].Query)
		}
		if len(req.Queries[0].Params) != 1 || req.Queries[0].Params[0] != "🐱 oren" {
			t.Errorf("params pertama = %#v", req.Queries[0].Params)
		}
		if req.Queries[1].Query != "UPDATE hitungan SET n = n + 1" || len(req.Queries[1].Params) != 0 {
			t.Errorf("kueri kedua = %#v", req.Queries[1])
		}
		io.WriteString(w, `{
			"results": [
				{"command":"INSERT","fields":[{"name":"id"}],"rows":[[1]],"rowCount":1,"rowAsArray":true},
				{"command":"UPDATE","fields":null,"rows":null,"rowCount":3,"rowAsArray":true}
			]
		}`)
	})

	hasil, err := klien.Transaksi(context.Background(),
		Kueri{SQL: "INSERT INTO pengguna (nama) VALUES ($1) RETURNING id", Params: []any{"🐱 oren"}},
		Kueri{SQL: "UPDATE hitungan SET n = n + 1"},
	)
	if err != nil {
		t.Fatalf("Transaksi() error: %v", err)
	}
	if len(hasil) != 2 {
		t.Fatalf("jumlah hasil = %d, mau 2", len(hasil))
	}
	if hasil[0].Perintah != "INSERT" || hasil[0].Jumlah != 1 || len(hasil[0].Baris) != 1 {
		t.Errorf("hasil pertama = %#v", hasil[0])
	}
	if angka, ok := hasil[0].Baris[0][0].(json.Number); !ok || angka.String() != "1" {
		t.Errorf("id = %#v, mau json.Number 1", hasil[0].Baris[0][0])
	}
	if hasil[1].Perintah != "UPDATE" || hasil[1].Jumlah != 3 || len(hasil[1].Kolom) != 0 {
		t.Errorf("hasil kedua = %#v", hasil[1])
	}
}

func TestTransaksiKosong(t *testing.T) {
	dipanggil := false
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		dipanggil = true
	})
	if _, err := klien.Transaksi(context.Background()); err == nil || !strings.Contains(err.Error(), "daftar kueri kosong") {
		t.Fatalf("error = %v, mau daftar kueri kosong", err)
	}
	if _, err := klien.Transaksi(context.Background(), Kueri{SQL: " "}); err == nil || !strings.Contains(err.Error(), "kueri ke-1 kosong") {
		t.Fatalf("error = %v, mau kueri ke-1 kosong", err)
	}
	if dipanggil {
		t.Errorf("server dipanggil padahal transaksi tidak valid")
	}
}

func TestTransaksiGalat(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"message":"duplicate key value violates unique constraint","code":"23505"}`)
	})
	_, err := klien.Transaksi(context.Background(), Kueri{SQL: "INSERT INTO pengguna (nama) VALUES ($1)", Params: []any{"🐱 oren"}})
	var galat *GalatDB
	if !errors.As(err, &galat) || galat.Kode != "23505" {
		t.Fatalf("error = %v, mau *GalatDB 23505", err)
	}
}

func TestTransaksiJumlahHasilTidakCocok(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"results":[{"command":"SELECT","fields":[],"rows":[],"rowCount":0}]}`)
	})
	_, err := klien.Transaksi(context.Background(),
		Kueri{SQL: "SELECT 1"}, Kueri{SQL: "SELECT 2"})
	if err == nil || !strings.Contains(err.Error(), "jumlah hasil transaksi") {
		t.Fatalf("error = %v, mau jumlah hasil transaksi", err)
	}
}

func TestTutup(t *testing.T) {
	klien := klienUji(t, func(w http.ResponseWriter, r *http.Request) {})
	if err := klien.Tutup(); err != nil {
		t.Errorf("Tutup() error: %v", err)
	}
	// Klien dengan batas waktu khusus tetap aman ditutup.
	c, err := Buka(Opsi{Koneksi: koneksiUji, HTTP: &http.Client{Timeout: time.Second}})
	if err != nil {
		t.Fatalf("Buka() error: %v", err)
	}
	if err := c.Tutup(); err != nil {
		t.Errorf("Tutup() error: %v", err)
	}
}
