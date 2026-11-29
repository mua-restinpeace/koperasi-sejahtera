package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/config"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/database"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/service"
	"golang.org/x/term"
)

func main() {
	username := flag.String("username", "", "Username pengguna")
	nama := flag.String("nama", "", "Nama lengkap pengguna")
	role := flag.String("role", "pengurus", "Role: pengurus atau admin")
	flag.Parse()

	*username = strings.TrimSpace(*username)
	*nama = strings.TrimSpace(*nama)

	if *username == "" || len(*username) > 50 {
		fmt.Fprintln(os.Stderr, "Username wajib diisi dan maksimal 50 karakter.")
		os.Exit(1)
	}
	if *nama == "" || len(*nama) > 100 {
		fmt.Fprintln(os.Stderr, "Nama wajib diisi dan maksimal 100 karakter.")
		os.Exit(1)
	}
	if *role != "admin" && *role != "pengurus" {
		fmt.Fprintln(os.Stderr, "Role hanya boleh admin atau pengurus.")
		os.Exit(1)
	}

	if !term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprintln(os.Stderr, "Jalankan program langsung dari terminal agar password dapat dimasukkan secara tersembunyi.")
		os.Exit(1)
	}

	fmt.Print("Password baru: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Gagal membaca password: %v\n", err)
		os.Exit(1)
	}

	fmt.Print("Ulangi password: ")
	konfirmasi, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Gagal membaca konfirmasi: %v\n", err)
		os.Exit(1)
	}

	if string(password) != string(konfirmasi) {
		fmt.Fprintln(os.Stderr, "Password dan konfirmasi tidak sama.")
		os.Exit(1)
	}
	if len(password) < 8 {
		fmt.Fprintln(os.Stderr, "Password minimal 8 karakter.")
		os.Exit(1)
	}

	hash, err := (service.HasherPBKDF2{}).Hash(string(password))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Gagal membuat hash password: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Konfigurasi gagal: %v\n", err)
		os.Exit(1)
	}

	db, err := database.NewDB(ctx, cfg.DSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Koneksi database gagal: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	var id int64
	err = db.QueryRowContext(ctx,
		"SELECT id FROM pengguna WHERE username = ?",
		*username,
	).Scan(&id)

	if err == nil {
		fmt.Fprintln(os.Stderr, "Username sudah digunakan. Tidak ada data yang diubah.")
		os.Exit(1)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		fmt.Fprintf(os.Stderr, "Pemeriksaan username gagal: %v\n", err)
		os.Exit(1)
	}

	result, err := db.ExecContext(ctx, `
		INSERT INTO pengguna
			(username, password_hash, nama_lengkap, aktif, role)
		VALUES (?, ?, ?, 1, ?)`,
		*username, hash, *nama, *role,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Gagal membuat pengguna: %v\n", err)
		os.Exit(1)
	}

	id, err = result.LastInsertId()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Pengguna berhasil dibuat, tetapi ID gagal dibaca: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Pengguna berhasil dibuat.")
	fmt.Printf("ID       : %d\n", id)
	fmt.Printf("Username : %s\n", *username)
	fmt.Printf("Nama     : %s\n", *nama)
	fmt.Printf("Role     : %s\n", *role)
	fmt.Println("Status   : aktif")
}
