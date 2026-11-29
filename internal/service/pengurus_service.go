package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/mua-restinpeace/koperasi-sejahtera/internal/database"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/model"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/repository"
)

// PengurusRepository adalah kontrak repository untuk CRUD pengurus.
type PengurusRepository interface {
	ListPengurus(ctx context.Context, db database.DBTX) ([]model.Pengguna, error)
	CreatePengurus(ctx context.Context, db database.DBTX, username, passwordHash, namaLengkap string) (int64, error)
	UpdatePengurus(ctx context.Context, db database.DBTX, id int64, username, namaLengkap string) error
	UpdatePassword(ctx context.Context, db database.DBTX, id int64, passwordHash string) error
	DeactivatePengurus(ctx context.Context, db database.DBTX, id int64) error
	ActivatePengurus(ctx context.Context, db database.DBTX, id int64) error
}

// PengurusService menangani aturan bisnis akun pengurus.
type PengurusService struct {
	db     database.Sumber
	repo   PengurusRepository
	hasher PasswordHasher
}

// Input untuk membuat akun pengurus.
type BuatPengurusInput struct {
	Username    string
	NamaLengkap string
	Password    string
}

// Input untuk mengubah data pengurus.
type UbahPengurusInput struct {
	Username    string
	NamaLengkap string
}

// NewPengurusService membuat service CRUD pengurus.
func NewPengurusService(
	db database.Sumber,
	repo PengurusRepository,
	hasher PasswordHasher,
) *PengurusService {
	return &PengurusService{
		db:     db,
		repo:   repo,
		hasher: hasher,
	}
}

// Daftar mengambil seluruh akun pengurus.
func (s *PengurusService) Daftar(ctx context.Context) ([]model.Pengguna, error) {
	return s.repo.ListPengurus(ctx, s.db)
}

// Buat membuat akun pengurus baru.
func (s *PengurusService) Buat(ctx context.Context, in BuatPengurusInput) (int64, error) {
	in.Username = strings.TrimSpace(in.Username)
	in.NamaLengkap = strings.TrimSpace(in.NamaLengkap)

	pesan := make(map[string]string)

	if in.Username == "" {
		pesan["username"] = "username wajib diisi"
	} else if utf8.RuneCountInString(in.Username) > 50 {
		pesan["username"] = "maksimal 50 karakter"
	}

	if in.NamaLengkap == "" {
		pesan["nama_lengkap"] = "nama lengkap wajib diisi"
	} else if utf8.RuneCountInString(in.NamaLengkap) > 100 {
		pesan["nama_lengkap"] = "maksimal 100 karakter"
	}

	if len(in.Password) < 8 {
		pesan["password"] = "password minimal 8 karakter"
	}

	if len(pesan) > 0 {
		return 0, &ValidasiError{Pesan: pesan}
	}

	passwordHash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return 0, err
	}

	id, err := s.repo.CreatePengurus(
		ctx,
		s.db,
		in.Username,
		passwordHash,
		in.NamaLengkap,
	)

	if errors.Is(err, repository.ErrDuplikat) {
		return 0, &ValidasiError{
			Pesan: map[string]string{
				"username": "username sudah digunakan",
			},
		}
	}

	return id, err
}

// Ubah mengubah username dan nama lengkap pengurus.
func (s *PengurusService) Ubah(
	ctx context.Context,
	id int64,
	in UbahPengurusInput,
) error {
	in.Username = strings.TrimSpace(in.Username)
	in.NamaLengkap = strings.TrimSpace(in.NamaLengkap)

	pesan := make(map[string]string)

	if id <= 0 {
		return repository.ErrTidakDitemukan
	}

	if in.Username == "" {
		pesan["username"] = "username wajib diisi"
	} else if utf8.RuneCountInString(in.Username) > 50 {
		pesan["username"] = "maksimal 50 karakter"
	}

	if in.NamaLengkap == "" {
		pesan["nama_lengkap"] = "nama lengkap wajib diisi"
	} else if utf8.RuneCountInString(in.NamaLengkap) > 100 {
		pesan["nama_lengkap"] = "maksimal 100 karakter"
	}

	if len(pesan) > 0 {
		return &ValidasiError{Pesan: pesan}
	}

	err := s.repo.UpdatePengurus(
		ctx,
		s.db,
		id,
		in.Username,
		in.NamaLengkap,
	)

	if errors.Is(err, repository.ErrDuplikat) {
		return &ValidasiError{
			Pesan: map[string]string{
				"username": "username sudah digunakan",
			},
		}
	}

	return err
}

// UbahPassword mengganti password pengurus.
func (s *PengurusService) UbahPassword(
	ctx context.Context,
	id int64,
	password string,
) error {
	if id <= 0 {
		return repository.ErrTidakDitemukan
	}

	if len(password) < 8 {
		return &ValidasiError{
			Pesan: map[string]string{
				"password": "password minimal 8 karakter",
			},
		}
	}

	passwordHash, err := s.hasher.Hash(password)
	if err != nil {
		return err
	}

	return s.repo.UpdatePassword(ctx, s.db, id, passwordHash)
}

// Nonaktifkan menonaktifkan akun pengurus.
func (s *PengurusService) Nonaktifkan(ctx context.Context, id int64) error {
	if id <= 0 {
		return repository.ErrTidakDitemukan
	}

	return s.repo.DeactivatePengurus(ctx, s.db, id)
}

// Aktifkan mengaktifkan kembali akun pengurus.
func (s *PengurusService) Aktifkan(ctx context.Context, id int64) error {
	if id <= 0 {
		return repository.ErrTidakDitemukan
	}

	return s.repo.ActivatePengurus(ctx, s.db, id)
}
