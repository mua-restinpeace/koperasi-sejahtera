package repository

import (
	"context"

	"github.com/mua-restinpeace/koperasi-sejahtera/internal/database"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/model"
)

var (
	ErrPenggunaTidakDitemuan = ErrTidakDitemukan
)

type PenggunaRepo struct{}

// CariByUsername mencari pengguna berdasarkan username.
func (PenggunaRepo) CariByUsername(ctx context.Context, db database.DBTX, username string) (model.Pengguna, error) {
	var p model.Pengguna

	query := `SELECT id, username, password_hash, nama_lengkap, aktif, role
		FROM pengguna WHERE username = ?`

	err := db.QueryRowContext(ctx, query, username).Scan(
		&p.ID, &p.Username, &p.PasswordHash,
		&p.NamaLengkap, &p.Aktif, &p.Role,
	)

	return p, petakanError(err, "CariByUsername")
}

// CariByID mencari pengguna berdasarkan ID.
func (PenggunaRepo) CariByID(ctx context.Context, db database.DBTX, id int64) (model.Pengguna, error) {
	var p model.Pengguna

	query := `SELECT id, username, password_hash, nama_lengkap, aktif, role
		FROM pengguna WHERE id = ?`

	err := db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.Username, &p.PasswordHash,
		&p.NamaLengkap, &p.Aktif, &p.Role,
	)

	return p, petakanError(err, "CariByID")
}

// ListPengurus mengambil seluruh akun dengan role pengurus.
func (PenggunaRepo) ListPengurus(ctx context.Context, db database.DBTX) ([]model.Pengguna, error) {
	query := `SELECT id, username, password_hash, nama_lengkap, aktif, role
		FROM pengguna
		WHERE role = 'pengurus'
		ORDER BY nama_lengkap ASC`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, petakanError(err, "ListPengurus")
	}
	defer rows.Close()

	var daftar []model.Pengguna

	for rows.Next() {
		var p model.Pengguna

		err := rows.Scan(
			&p.ID, &p.Username, &p.PasswordHash,
			&p.NamaLengkap, &p.Aktif, &p.Role,
		)
		if err != nil {
			return nil, petakanError(err, "scan ListPengurus")
		}

		daftar = append(daftar, p)
	}

	if err := rows.Err(); err != nil {
		return nil, petakanError(err, "ListPengurus")
	}

	return daftar, nil
}

// CreatePengurus membuat akun baru dengan role pengurus.
// PasswordHash harus sudah dihasilkan oleh PasswordHasher.
func (PenggunaRepo) CreatePengurus(ctx context.Context, db database.DBTX, username, passwordHash, namaLengkap string) (int64, error) {
	query := `INSERT INTO pengguna
		(username, password_hash, nama_lengkap, aktif, role)
		VALUES (?, ?, ?, 1, 'pengurus')`

	result, err := db.ExecContext(ctx, query, username, passwordHash, namaLengkap)
	if dataDuplikat(err) {
		return 0, ErrDuplikat
	}
	if err != nil {
		return 0, petakanError(err, "CreatePengurus")
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, petakanError(err, "CreatePengurus LastInsertId")
	}

	return id, nil
}

// UpdatePengurus mengubah username dan nama akun pengurus.
// Akun davin tidak boleh diubah melalui fitur ini.
func (PenggunaRepo) UpdatePengurus(ctx context.Context, db database.DBTX, id int64, username, namaLengkap string) error {
	query := `UPDATE pengguna
		SET username = ?, nama_lengkap = ?
		WHERE id = ? AND role = 'pengurus' AND username <> 'davin'`

	result, err := db.ExecContext(ctx, query, username, namaLengkap, id)
	if dataDuplikat(err) {
		return ErrDuplikat
	}
	if err != nil {
		return petakanError(err, "UpdatePengurus")
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return petakanError(err, "UpdatePengurus RowsAffected")
	}
	if affected == 0 {
		return ErrTidakDitemukan
	}

	return nil
}

// UpdatePassword mengganti password akun pengurus.
// PasswordHash harus sudah dihasilkan oleh PasswordHasher.
func (PenggunaRepo) UpdatePassword(ctx context.Context, db database.DBTX, id int64, passwordHash string) error {
	query := `UPDATE pengguna
		SET password_hash = ?
		WHERE id = ? AND role = 'pengurus' AND username <> 'davin'`

	result, err := db.ExecContext(ctx, query, passwordHash, id)
	if err != nil {
		return petakanError(err, "UpdatePassword")
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return petakanError(err, "UpdatePassword RowsAffected")
	}
	if affected == 0 {
		return ErrTidakDitemukan
	}

	return nil
}

// DeactivatePengurus menonaktifkan akun pengurus tanpa menghapus data.
// Akun davin tidak boleh dinonaktifkan melalui fitur ini.
func (PenggunaRepo) DeactivatePengurus(ctx context.Context, db database.DBTX, id int64) error {
	query := `UPDATE pengguna
		SET aktif = 0
		WHERE id = ? AND role = 'pengurus'
		AND username <> 'davin' AND aktif = 1`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return petakanError(err, "DeactivatePengurus")
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return petakanError(err, "DeactivatePengurus RowsAffected")
	}
	if affected == 0 {
		return ErrTidakDitemukan
	}

	return nil
}

// ActivatePengurus mengaktifkan kembali akun pengurus.
// Akun davin tidak dapat diubah melalui fitur ini.
func (PenggunaRepo) ActivatePengurus(ctx context.Context, db database.DBTX, id int64) error {
	query := `UPDATE pengguna
		SET aktif = 1
		WHERE id = ? AND role = 'pengurus'
		AND username <> 'davin' AND aktif = 0`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return petakanError(err, "ActivatePengurus")
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return petakanError(err, "ActivatePengurus RowsAffected")
	}
	if affected == 0 {
		return ErrTidakDitemukan
	}

	return nil
}
