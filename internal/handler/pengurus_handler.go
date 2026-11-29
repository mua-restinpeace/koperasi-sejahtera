package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/mua-restinpeace/koperasi-sejahtera/internal/model"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/repository"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/service"
)

type PengurusService interface {
	Daftar(ctx context.Context) ([]model.Pengguna, error)
	Buat(ctx context.Context, in service.BuatPengurusInput) (int64, error)
	Ubah(ctx context.Context, id int64, in service.UbahPengurusInput) error
	UbahPassword(ctx context.Context, id int64, password string) error
	Nonaktifkan(ctx context.Context, id int64) error
	Aktifkan(ctx context.Context, id int64) error
}

type dataListPengurus struct {
	Halaman
	Pengurus []model.Pengguna
}

type dataFormPengurus struct {
	Halaman
	ID     int64
	IsEdit bool
	Isian  service.BuatPengurusInput
	Error  map[string]string
}

func (h *Handler) DaftarPengurus(w http.ResponseWriter, r *http.Request) {
	daftar, err := h.svc.Pengurus.Daftar(r.Context())
	if err != nil {
		h.error(w, r, err)
		return
	}

	hal := h.halaman(r, "Manajemen Pengurus", "pengurus")
	if r.URL.Query().Get("berhasil") == "tambah" {
		hal.Pesan = "Pengurus berhasil ditambahkan"
	} else if r.URL.Query().Get("berhasil") == "ubah" {
		hal.Pesan = "Data pengurus berhasil diubah"
	} else if r.URL.Query().Get("berhasil") == "password" {
		hal.Pesan = "Password berhasil diubah"
	} else if r.URL.Query().Get("berhasil") == "nonaktif" {
		hal.Pesan = "Akun pengurus berhasil dinonaktifkan"
	}

	h.render(w, http.StatusOK, "pages/pengurus.html", dataListPengurus{
		Halaman:  hal,
		Pengurus: daftar,
	})
}

func (h *Handler) FormTambahPengurus(w http.ResponseWriter, r *http.Request) {
	h.render(w, http.StatusOK, "pages/pengurus_form.html", dataFormPengurus{
		Halaman: h.halaman(r, "Tambah Pengurus", "pengurus"),
	})
}

func (h *Handler) SimpanPengurus(w http.ResponseWriter, r *http.Request) {
	in := service.BuatPengurusInput{
		Username:    r.PostFormValue("username"),
		NamaLengkap: r.PostFormValue("nama_lengkap"),
		Password:    r.PostFormValue("password"),
	}

	_, err := h.svc.Pengurus.Buat(r.Context(), in)
	var ve *service.ValidasiError

	switch {
	case errors.As(err, &ve):
		h.render(w, http.StatusUnprocessableEntity, "pages/pengurus_form.html", dataFormPengurus{
			Halaman: h.halaman(r, "Tambah Pengurus", "pengurus"),
			Isian:   in,
			Error:   ve.Pesan,
		})
	case err != nil:
		h.error(w, r, err)
	default:
		http.Redirect(w, r, "/pengurus?berhasil=tambah", http.StatusSeeOther)
	}
}

func (h *Handler) FormUbahPengurus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		h.notFound(w)
		return
	}

	daftar, err := h.svc.Pengurus.Daftar(r.Context())
	if err != nil {
		h.error(w, r, err)
		return
	}

	for _, p := range daftar {
		if p.ID == id {
			if p.Username == "davin" {
				http.Error(w, "Akun ini tidak dapat diubah melalui menu CRUD", http.StatusForbidden)
				return
			}

			h.render(w, http.StatusOK, "pages/pengurus_form.html", dataFormPengurus{
				Halaman: h.halaman(r, "Ubah Pengurus", "pengurus"),
				ID:      p.ID,
				IsEdit:  true,
				Isian: service.BuatPengurusInput{
					Username:    p.Username,
					NamaLengkap: p.NamaLengkap,
				},
			})
			return
		}
	}

	h.notFound(w)
}

func (h *Handler) SimpanUbahPengurus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		h.notFound(w)
		return
	}

	in := service.UbahPengurusInput{
		Username:    r.PostFormValue("username"),
		NamaLengkap: r.PostFormValue("nama_lengkap"),
	}

	err = h.svc.Pengurus.Ubah(r.Context(), id, in)
	var ve *service.ValidasiError

	switch {
	case errors.Is(err, repository.ErrTidakDitemukan):
		h.notFound(w)
	case errors.As(err, &ve):
		h.render(w, http.StatusUnprocessableEntity, "pages/pengurus_form.html", dataFormPengurus{
			Halaman: h.halaman(r, "Ubah Pengurus", "pengurus"),
			ID:      id,
			IsEdit:  true,
			Isian: service.BuatPengurusInput{
				Username:    in.Username,
				NamaLengkap: in.NamaLengkap,
			},
			Error: ve.Pesan,
		})
	case err != nil:
		h.error(w, r, err)
	default:
		http.Redirect(w, r, "/pengurus?berhasil=ubah", http.StatusSeeOther)
	}
}

func (h *Handler) UbahPasswordPengurus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		h.notFound(w)
		return
	}

	err = h.svc.Pengurus.UbahPassword(r.Context(), id, r.PostFormValue("password"))
	switch {
	case errors.Is(err, repository.ErrTidakDitemukan):
		h.notFound(w)
	case err != nil:
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			http.Error(w, ve.Pesan["password"], http.StatusUnprocessableEntity)
			return
		}
		h.error(w, r, err)
	default:
		http.Redirect(w, r, "/pengurus?berhasil=password", http.StatusSeeOther)
	}
}

func (h *Handler) NonaktifkanPengurus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		h.notFound(w)
		return
	}

	err = h.svc.Pengurus.Nonaktifkan(r.Context(), id)
	switch {
	case errors.Is(err, repository.ErrTidakDitemukan):
		h.notFound(w)
	case err != nil:
		h.error(w, r, err)
	default:
		http.Redirect(w, r, "/pengurus?berhasil=nonaktif", http.StatusSeeOther)
	}
}

func (h *Handler) AktifkanPengurus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		h.notFound(w)
		return
	}

	err = h.svc.Pengurus.Aktifkan(r.Context(), id)
	switch {
	case errors.Is(err, repository.ErrTidakDitemukan):
		h.notFound(w)
	case err != nil:
		h.error(w, r, err)
	default:
		http.Redirect(w, r, "/pengurus?berhasil=aktif", http.StatusSeeOther)
	}
}
