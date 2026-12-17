// Package neon menyediakan akses sederhana ke database Neon melalui SQL over HTTP.
//
// Client memakai connection string Neon (postgresql://...) dan mengirim kueri
// ke endpoint https://<host>/sql. Package ini hanya memakai pustaka standar Go.
package neon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	// BatasWaktuBawaan adalah batas waktu permintaan HTTP bawaan.
	BatasWaktuBawaan = 30 * time.Second
	// batasRespons adalah ukuran maksimum body respons yang dibaca (64 MB).
	batasRespons = 64 << 20
	// batasPesanGalat adalah panjang maksimum potongan body galat non-JSON.
	batasPesanGalat = 200
)

// EnvKoneksi adalah nama environment yang dibaca oleh BukaDariEnv.
const EnvKoneksi = "DATABASE_URL"

// Opsi mengatur cara Client terhubung ke Neon.
type Opsi struct {
	// Koneksi adalah connection string Neon. Contoh:
	// postgresql://user:password@ep-xxx.region.aws.neon.tech/neondb?sslmode=require
	Koneksi string

	// Alamat adalah URL endpoint SQL over HTTP. Jika kosong, dipakai
	// https://<host>/sql dari Koneksi. Isi hanya untuk pengujian atau proksi.
	Alamat string

	// HTTP adalah klien HTTP yang dipakai. Jika nil, dipakai klien baru
	// dengan BatasWaktuBawaan.
	HTTP *http.Client
}

// Kueri adalah satu perintah SQL beserta parameternya.
type Kueri struct {
	SQL    string
	Params []any
}

// Hasil adalah hasil satu kueri.
type Hasil struct {
	Perintah string   // command tag PostgreSQL, misalnya SELECT atau INSERT
	Kolom    []string // nama kolom sesuai urutan
	Baris    [][]any  // nilai tiap baris sesuai urutan Kolom
	Jumlah   int      // jumlah baris yang dikenai kueri (rowCount)
}

// GalatDB adalah galat yang dikembalikan database Neon.
type GalatDB struct {
	Status int    // status HTTP respons
	Kode   string // kode galat PostgreSQL, misalnya 42P01
	Pesan  string // pesan galat
	Detail string // detail tambahan
	Saran  string // saran perbaikan
}

func (g *GalatDB) Error() string {
	var b strings.Builder
	b.WriteString("neon: ")
	if g.Kode != "" {
		b.WriteString(g.Kode + ": ")
	}
	b.WriteString(g.Pesan)
	if g.Detail != "" {
		b.WriteString(" (" + g.Detail + ")")
	}
	return b.String()
}

// Client adalah klien database Neon.
type Client struct {
	koneksi string
	alamat  string
	http    *http.Client
}

// Buka membuat Client baru dari connection string Neon.
func Buka(opsi Opsi) (*Client, error) {
	koneksi := strings.TrimSpace(opsi.Koneksi)
	if koneksi == "" {
		return nil, errors.New("neon: connection string kosong")
	}
	alamat := strings.TrimSpace(opsi.Alamat)
	if alamat == "" {
		u, err := url.Parse(koneksi)
		if err != nil {
			return nil, fmt.Errorf("neon: connection string tidak valid: %w", err)
		}
		switch u.Scheme {
		case "postgres", "postgresql":
		default:
			return nil, fmt.Errorf("neon: skema connection string harus postgres atau postgresql, bukan %q", u.Scheme)
		}
		host := u.Hostname()
		if host == "" {
			return nil, errors.New("neon: host connection string kosong")
		}
		alamat = "https://" + host + "/sql"
	} else {
		u, err := url.Parse(alamat)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return nil, fmt.Errorf("neon: alamat endpoint tidak valid: %q", alamat)
		}
	}
	klienHTTP := opsi.HTTP
	if klienHTTP == nil {
		klienHTTP = &http.Client{Timeout: BatasWaktuBawaan}
	}
	return &Client{koneksi: koneksi, alamat: alamat, http: klienHTTP}, nil
}

// BukaDariEnv membuat Client dari environment DATABASE_URL.
func BukaDariEnv() (*Client, error) {
	koneksi := os.Getenv(EnvKoneksi)
	if strings.TrimSpace(koneksi) == "" {
		return nil, fmt.Errorf("neon: environment %s belum diisi", EnvKoneksi)
	}
	return Buka(Opsi{Koneksi: koneksi})
}

// Tutup menutup koneksi HTTP yang menganggur.
func (c *Client) Tutup() error {
	if c == nil {
		return nil
	}
	if c.http != nil {
		c.http.CloseIdleConnections()
	}
	return nil
}

// Query menjalankan satu kueri dan mengembalikan hasilnya.
// Placeholder parameter memakai format PostgreSQL: $1, $2, dan seterusnya.
func (c *Client) Query(ctx context.Context, sql string, params ...any) (Hasil, error) {
	if c == nil {
		return Hasil{}, errors.New("neon: client nil")
	}
	if strings.TrimSpace(sql) == "" {
		return Hasil{}, errors.New("neon: kueri kosong")
	}
	body, err := json.Marshal(permintaan{Query: sql, Params: paramsTanpaNil(params)})
	if err != nil {
		return Hasil{}, fmt.Errorf("neon: gagal menyiapkan kueri: %w", err)
	}
	isi, err := c.kirim(ctx, body)
	if err != nil {
		return Hasil{}, err
	}
	var r responsKueri
	if err := decodeJSON(isi, &r); err != nil {
		return Hasil{}, fmt.Errorf("neon: respons tidak valid: %w", err)
	}
	return r.hasil(), nil
}

// Transaksi menjalankan beberapa kueri dalam satu transaksi.
// Semua kueri dikirim sekaligus dan dijalankan atomik oleh Neon.
func (c *Client) Transaksi(ctx context.Context, daftar ...Kueri) ([]Hasil, error) {
	if c == nil {
		return nil, errors.New("neon: client nil")
	}
	if len(daftar) == 0 {
		return nil, errors.New("neon: daftar kueri kosong")
	}
	kueri := make([]permintaan, len(daftar))
	for i, k := range daftar {
		if strings.TrimSpace(k.SQL) == "" {
			return nil, fmt.Errorf("neon: kueri ke-%d kosong", i+1)
		}
		kueri[i] = permintaan{Query: k.SQL, Params: paramsTanpaNil(k.Params)}
	}
	body, err := json.Marshal(struct {
		Queries []permintaan `json:"queries"`
	}{Queries: kueri})
	if err != nil {
		return nil, fmt.Errorf("neon: gagal menyiapkan transaksi: %w", err)
	}
	isi, err := c.kirim(ctx, body)
	if err != nil {
		return nil, err
	}
	var r struct {
		Results []responsKueri `json:"results"`
	}
	if err := decodeJSON(isi, &r); err != nil {
		return nil, fmt.Errorf("neon: respons tidak valid: %w", err)
	}
	if len(r.Results) != len(daftar) {
		return nil, fmt.Errorf("neon: jumlah hasil transaksi %d, mau %d", len(r.Results), len(daftar))
	}
	hasil := make([]Hasil, len(r.Results))
	for i, rr := range r.Results {
		hasil[i] = rr.hasil()
	}
	return hasil, nil
}

type permintaan struct {
	Query  string `json:"query"`
	Params []any  `json:"params"`
}

type responsKueri struct {
	Command string `json:"command"`
	Fields  []struct {
		Name string `json:"name"`
	} `json:"fields"`
	Rows     [][]any `json:"rows"`
	RowCount *int    `json:"rowCount"`
}

func (r responsKueri) hasil() Hasil {
	h := Hasil{Perintah: r.Command, Kolom: []string{}, Baris: [][]any{}}
	for _, f := range r.Fields {
		h.Kolom = append(h.Kolom, f.Name)
	}
	if r.Rows != nil {
		h.Baris = r.Rows
	}
	if r.RowCount != nil {
		h.Jumlah = *r.RowCount
	}
	return h
}

func (c *Client) kirim(ctx context.Context, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.alamat, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("neon: gagal membuat permintaan: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Neon-Connection-String", c.koneksi)
	req.Header.Set("Neon-Array-Mode", "true")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("neon: gagal menghubungi Neon: %w", err)
	}
	defer res.Body.Close()
	isi, err := io.ReadAll(io.LimitReader(res.Body, batasRespons+1))
	if err != nil {
		return nil, fmt.Errorf("neon: gagal membaca respons: %w", err)
	}
	if len(isi) > batasRespons {
		return nil, errors.New("neon: respons melebihi 64 MB")
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, galatDariStatus(res.StatusCode, isi)
	}
	return isi, nil
}

func galatDariStatus(status int, isi []byte) error {
	var e struct {
		Message string `json:"message"`
		Code    string `json:"code"`
		Detail  string `json:"detail"`
		Hint    string `json:"hint"`
	}
	g := &GalatDB{Status: status}
	if err := json.Unmarshal(isi, &e); err == nil && (e.Message != "" || e.Code != "") {
		g.Kode = e.Code
		g.Pesan = e.Message
		g.Detail = e.Detail
		g.Saran = e.Hint
		if g.Pesan == "" {
			g.Pesan = http.StatusText(status)
		}
		return g
	}
	teks := strings.TrimSpace(string(isi))
	if rune := []rune(teks); len(rune) > batasPesanGalat {
		teks = string(rune[:batasPesanGalat]) + "..."
	}
	if teks == "" {
		teks = http.StatusText(status)
	}
	return &GalatDB{Status: status, Pesan: fmt.Sprintf("HTTP %d: %s", status, teks)}
}

func decodeJSON(isi []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(isi))
	dec.UseNumber()
	return dec.Decode(v)
}

func paramsTanpaNil(params []any) []any {
	if params == nil {
		return []any{}
	}
	return params
}
