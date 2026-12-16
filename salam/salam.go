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
