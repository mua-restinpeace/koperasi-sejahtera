package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/mua-restinpeace/koperasi-sejahtera/internal/model"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/service"
)

type PembayaranService interface {
	GetDetailPinjaman(
		ctx context.Context,
		idPinjaman int64,
	) (service.DetailPinjaman, error)

	PratinjauTagihanAngsuran(
		ctx context.Context,
		idPinjaman int64,
		tanggalBayar time.Time,
	) (model.RincianTagihanAngsuran, error)

	CatatPembayaran(
		ctx context.Context,
		idPinjaman int64,
		in service.CatatPembayaranInput,
	) (int64, error)

	CatatPelunasan(
		ctx context.Context,
		idPinjaman int64,
		in service.CatatPelunasanInput,
	) (service.HasilPelunasan, error)

	BatalkanPembayaran(
		ctx context.Context,
		idPembayaran int64,
		alasan string,
	) (int64, error)
}

type HalamanDetailPinjaman struct {
	Halaman
	Detail service.DetailPinjaman
	Error  map[string]string
}

// CatatPembayaran mencatat pembayaran angsuran.
func (h *Handler) CatatPembayaran(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.notFound(w)
		return
	}

	tanggal, _ := time.Parse("2006-01-02", r.PostFormValue("tanggal_bayar"))

	_, err := h.svc.Pembayaran.CatatPembayaran(
		r.Context(),
		id,
		service.CatatPembayaranInput{
			TanggalBayar: tanggal,
			Jumlah:       parseJumlah(r.PostFormValue("jumlah")),
			Keterangan:   r.PostFormValue("keterangan"),
		},
	)

	h.hasilPembayaran(w, r, id, "pembayaran", err)
}

// CatatPelunasan mencatat pelunasan pinjaman.
func (h *Handler) CatatPelunasan(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.notFound(w)
		return
	}

	tanggal, _ := time.Parse("2006-01-02", r.PostFormValue("tanggal_bayar"))

	_, err := h.svc.Pembayaran.CatatPelunasan(
		r.Context(),
		id,
		service.CatatPelunasanInput{
			TanggalBayar: tanggal,
			Keterangan:   r.PostFormValue("keterangan"),
		},
	)

	h.hasilPembayaran(w, r, id, "pelunasan", err)
}

// PratinjauTagihanAngsuran menampilkan rincian tagihan berdasarkan tanggal pilihan.
func (h *Handler) PratinjauTagihanAngsuran(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := idDariPath(r)
	if !ok {
		h.notFound(w)
		return
	}

	tanggal, err := time.Parse(
		"2006-01-02",
		r.URL.Query().Get("tanggal_bayar"),
	)
	if err != nil {
		http.Error(w, "Tanggal pembayaran tidak valid", http.StatusBadRequest)
		return
	}

	rincian, err := h.svc.Pembayaran.PratinjauTagihanAngsuran(
		r.Context(),
		id,
		tanggal,
	)

	var ve *service.ValidasiError
	switch {
	case errors.Is(err, service.ErrPinjamanTidakDitemukan):
		h.notFound(w)
		return
	case errors.Is(err, service.ErrPinjamanTidakAktif):
		http.Error(w, "Pinjaman tidak aktif", http.StatusUnprocessableEntity)
		return
	case errors.As(err, &ve):
		http.Error(w, "Data pratinjau tidak valid", http.StatusBadRequest)
		return
	case err != nil:
		h.internalError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	if err := json.NewEncoder(w).Encode(rincian); err != nil {
		h.internalError(w, r, err)
	}
}

// BatalkanPembayaran membatalkan pembayaran berdasarkan ID pembayaran.
func (h *Handler) BatalkanPembayaran(w http.ResponseWriter, r *http.Request) {
	idPinjaman, ok := idDariPath(r)
	if !ok {
		h.notFound(w)
		return
	}

	idPembayaran, err := strconv.ParseInt(r.PathValue("pembayaranID"), 10, 64)
	if err != nil || idPembayaran <= 0 {
		h.notFound(w)
		return
	}

	_, err = h.svc.Pembayaran.BatalkanPembayaran(
		r.Context(),
		idPembayaran,
		r.PostFormValue("alasan"),
	)

	h.hasilPembayaran(w, r, idPinjaman, "batal", err)
}

// halamanDetailPinjaman memuat ulang halaman detail beserta pesan kesalahan.
func (h *Handler) halamanDetailPinjaman(
	w http.ResponseWriter,
	r *http.Request,
	id int64,
	status int,
	galat map[string]string,
	pesan string,
) {
	h.renderDetailPinjaman(
		w,
		r,
		id,
		status,
		galat,
		pesan,
	)
}

// hasilPembayaran menangani hasil transaksi pembayaran.
func (h *Handler) hasilPembayaran(
	w http.ResponseWriter,
	r *http.Request,
	idPinjaman int64,
	kode string,
	err error,
) {
	var ve *service.ValidasiError

	// Pembatalan tetap menggunakan halaman Detail Pinjaman.
	halamanDetail := kode == "batal"

	switch {
	case err == nil:
		tujuan := "angsuran"
		if halamanDetail {
			tujuan = "pinjaman"
		}

		http.Redirect(
			w,
			r,
			fmt.Sprintf("/%s/%d?berhasil=%s", tujuan, idPinjaman, kode),
			http.StatusSeeOther,
		)

	case errors.Is(err, service.ErrPinjamanTidakDitemukan),
		errors.Is(err, service.ErrPembayaranTidakDitemukan):
		h.notFound(w)

	case errors.As(err, &ve):
		if halamanDetail {
			h.halamanDetailPinjaman(
				w,
				r,
				idPinjaman,
				http.StatusUnprocessableEntity,
				ve.Pesan,
				"",
			)
		} else {
			h.renderHalamanPembayaranAngsuran(
				w,
				r,
				idPinjaman,
				http.StatusUnprocessableEntity,
				ve.Pesan,
				"",
			)
		}

	case errors.Is(err, service.ErrPinjamanTidakAktif),
		errors.Is(err, service.ErrPembayaranSudahDibatalkan):
		galat := map[string]string{"aturan": err.Error() + "."}

		if halamanDetail {
			h.halamanDetailPinjaman(
				w,
				r,
				idPinjaman,
				http.StatusConflict,
				galat,
				"",
			)
		} else {
			h.renderHalamanPembayaranAngsuran(
				w,
				r,
				idPinjaman,
				http.StatusConflict,
				galat,
				"",
			)
		}

	default:
		h.error(w, r, err)
	}
}

// parseJumlah mengubah nilai jumlah dari formulir menjadi bilangan bulat.
// Nilai tidak valid akan menjadi 0 dan ditolak oleh validasi service.
func parseJumlah(nilai string) int64 {
	jumlah, err := strconv.ParseInt(nilai, 10, 64)
	if err != nil {
		return 0
	}

	return jumlah
}

// pesanBerhasilPembayaran menentukan pesan setelah transaksi berhasil.
func pesanBerhasilPembayaran(kode string) string {
	switch kode {
	case "pembayaran":
		return "Pembayaran angsuran berhasil dicatat."
	case "pelunasan":
		return "Pelunasan pinjaman berhasil dicatat."
	case "batal":
		return "Pembayaran berhasil dibatalkan."
	default:
		return ""
	}
}
