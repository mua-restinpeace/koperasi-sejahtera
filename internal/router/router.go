package router

import (
	"log/slog"
	"net/http"

	"github.com/mua-restinpeace/koperasi-sejahtera/internal/handler"
	"github.com/mua-restinpeace/koperasi-sejahtera/internal/middleware"
	"github.com/mua-restinpeace/koperasi-sejahtera/static"
)

// maksBody adalah batas ukuran body permintaan (1 MiB)
const maksBody = 1 << 20

// router dipakai setiap fitur untuk mendaftarkan URLnya
type router struct {
	mux *http.ServeMux
	h   *handler.Handler
}

// Public mendaftarkan rute yangbisa diakses tanpa login
func (r *router) Public(pola string, fn http.HandlerFunc) {
	r.mux.Handle(pola, fn)
}

// Protected mendaftarkan rute yang wajib login
// untuk method selain GET, token SCSRF pada form diperiksa
// SEMUA rute fitur memakai ini
func (r *router) Protected(pola string, fn http.HandlerFunc) {
	r.mux.Handle(pola, middleware.RequireLogin(middleware.CSRF(fn)))
}

// AdminProtected mendaftarkan rute khusus admin.
func (r *router) AdminProtected(pola string, fn http.HandlerFunc) {
	r.mux.Handle(pola, middleware.RequireAdmin(middleware.CSRF(fn)))
}

// NewRouter mengembalikan seluruh rute aplikas
func NewRouter(h *handler.Handler, auth middleware.Authenticator, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	// Static files: tidak memerlukan login atau CSRF.
	mux.Handle(
		"GET /static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.FS(static.FS)),
		),
	)

	r := &router{mux: mux, h: h}

	r.Public("GET /healthz", h.Healthz)
	r.Public("GET /login", h.FormLogin)
	r.Public("POST /login", h.Login)
	r.Protected("GET /{$}", h.Beranda)
	r.Protected("POST /logout", h.Logout)

	// Manajemen Pengurus — khusus administrator
	r.AdminProtected("GET /pengurus", h.DaftarPengurus)
	r.AdminProtected("GET /pengurus/baru", h.FormTambahPengurus)
	r.AdminProtected("POST /pengurus", h.SimpanPengurus)
	r.AdminProtected("GET /pengurus/ubah/{id}", h.FormUbahPengurus)
	r.AdminProtected("POST /pengurus/ubah/{id}", h.SimpanUbahPengurus)
	r.AdminProtected("POST /pengurus/password/{id}", h.UbahPasswordPengurus)
	r.AdminProtected("POST /pengurus/nonaktifkan/{id}", h.NonaktifkanPengurus)
	r.AdminProtected("POST /pengurus/aktifkan/{id}", h.AktifkanPengurus)

	// Anggota
	r.Protected("GET /anggota", r.h.GetListFiltered)
	r.Protected("GET /anggota/baru", r.h.FormAnggota)
	r.Protected("POST /anggota", r.h.SimpanAnggota)
	r.Protected("GET /anggota/{id}", r.h.DetailAnggota)
	r.Protected("GET /anggota/ubah/{id}", r.h.FormUpdate)
	r.Protected("POST /anggota/ubah/{id}", r.h.SaveUpdateAnggota)
	r.Protected("GET /anggota/keluar/{id}", r.h.FormAnggoaResign)
	r.Protected("POST /anggota/keluar/{id}", r.h.AnggotaResign)

	// Simpanan
	r.Protected("GET /simpanan", r.h.GetListFiltered)
	r.Protected("GET /simpanan/{id}", r.h.GetSimpanan)
	r.Protected("POST /simpanan/{id}/wajib", r.h.SetorWajib)
	r.Protected("POST /simpanan/{id}/setor", r.h.SetorSukarela)
	r.Protected("POST /simpanan/{id}/tarik", r.h.TarikSukarela)
	r.Protected("POST /simpanan/transaksi/{id}/batal", r.h.BatalSimpanan)

	// Laporan
	r.Protected("GET /laporan", r.h.Laporan)
	r.Protected("GET /laporan/pinjaman", r.h.LaporanPinjaman)
	r.Protected("GET /laporan/pinjaman/{id}", r.h.LaporanKartu)
	r.Protected("GET /laporan/pinjaman/{id}/csv", r.h.LaporanKartuCSV)
	r.Protected("GET /laporan/pendapatan", r.h.LaporanPendapatan)
	r.Protected("GET /laporan/pendapatan/csv", r.h.LaporanPendapatanCSV)
	r.Protected("GET /laporan/tunggakan", r.h.LaporanTunggakan)
	r.Protected("GET /laporan/tunggakan/csv", r.h.LaporanTunggakanCSV)
	r.Protected("GET /laporan/simpanan-wajib", r.h.LaporanWajib)
	r.Protected("GET /laporan/simpanan-wajib/csv", r.h.LaporanWajibCSV)

	// Angsuran
	r.Protected("GET /angsuran", r.h.DaftarAngsuran)
	r.Protected("GET /angsuran/{id}", r.h.HalamanPembayaranAngsuran)

	// Pinjaman
	r.Protected("GET /pinjaman", r.h.DaftarPinjaman)
	r.Protected("GET /pinjaman/baru", r.h.FormPengajuan)
	r.Protected("POST /pinjaman", r.h.SimpanPinjaman)
	r.Protected("GET /pinjaman/{id}", r.h.DetailPinjaman)

	// Pembayaran dan pembatalan pembayaran
	r.Protected("GET /pinjaman/{id}/pratinjau-tagihan", r.h.PratinjauTagihanAngsuran)
	r.Protected("POST /pinjaman/{id}/pembayaran", r.h.CatatPembayaran)
	r.Protected("POST /pinjaman/{id}/pelunasan", r.h.CatatPelunasan)
	r.Protected("POST /pinjaman/{id}/pembayaran/{pembayaranID}/batal", r.h.BatalkanPembayaran)

	// urutan dari luar ke dalam: header, log, batas body, sesi, lalu mux.
	var out http.Handler = mux
	out = middleware.Sesi(auth)(out)
	out = middleware.BatasBody(maksBody)(out)
	out = middleware.Logging(log)(out)
	out = middleware.SecureHeaders(out)

	return out
}
