// Skrip ringan untuk tampilan. Tidak berisi aturan bisnis.
(function () {
  // Pesan sukses hilang sendiri setelah beberapa detik.
  document.querySelectorAll(".sukses").forEach(function (el) {
    setTimeout(function () {
      el.style.transition = "opacity .4s";
      el.style.opacity = "0";
      setTimeout(function () { el.remove(); }, 450);
    }, 5000);
  });
})();

document.addEventListener("DOMContentLoaded", function () {
    const tabs = document.querySelectorAll("[data-payment-tab]");

    if (tabs.length === 0) {
        return;
    }

    const panels = {
        angsuran: document.getElementById("panel-angsuran"),
        pelunasan: document.getElementById("panel-pelunasan")
    };

    function aktifkanTab(jenis) {
        tabs.forEach(function (tab) {
            const aktif = tab.dataset.paymentTab === jenis;

            tab.classList.toggle("active", aktif);
            tab.setAttribute("aria-selected", String(aktif));
            tab.setAttribute("tabindex", aktif ? "0" : "-1");
        });

        Object.entries(panels).forEach(function ([nama, panel]) {
            if (panel) {
                panel.hidden = nama !== jenis;
            }
        });
    }

    tabs.forEach(function (tab, index) {
        tab.addEventListener("click", function () {
            aktifkanTab(tab.dataset.paymentTab);
        });

        tab.addEventListener("keydown", function (event) {
            if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") {
                return;
            }

            event.preventDefault();

            const arah = event.key === "ArrowRight" ? 1 : -1;
            const tujuan = (index + arah + tabs.length) % tabs.length;

            tabs[tujuan].focus();
            aktifkanTab(tabs[tujuan].dataset.paymentTab);
        });
    });

    aktifkanTab("angsuran");
});


// Pratinjau rincian tagihan angsuran berdasarkan tanggal pembayaran.
document.addEventListener("DOMContentLoaded", function () {
    const rincian = document.getElementById("rincian-tagihan");
    const tanggalInput = document.getElementById("tanggal_bayar");

    // Berhenti jika halaman bukan halaman pembayaran angsuran.
    if (!rincian || !tanggalInput) {
        return;
    }

    const urlPreview = rincian.dataset.previewUrl;
    const status = document.getElementById("tagihan-status");

    const elemen = {
        pokok: document.getElementById("tagihan-sisa-pokok"),
        jasa: document.getElementById("tagihan-sisa-jasa"),
        denda: document.getElementById("tagihan-denda"),
        total: document.getElementById("tagihan-total")
    };

    const formatRupiah = new Intl.NumberFormat("id-ID", {
        style: "currency",
        currency: "IDR",
        maximumFractionDigits: 0
    });

    let nomorPermintaan = 0;

    function tampilkanNominal(data) {
        elemen.pokok.textContent = formatRupiah.format(data.SisaPokok || 0);
        elemen.jasa.textContent = formatRupiah.format(data.SisaJasa || 0);
        elemen.denda.textContent = formatRupiah.format(data.Denda || 0);
        elemen.total.textContent = formatRupiah.format(data.Total || 0);
    }

    async function muatRincianTagihan() {
        const tanggal = tanggalInput.value;
        const permintaanSaatIni = ++nomorPermintaan;

        if (!tanggal) {
            status.textContent = "Pilih tanggal pembayaran terlebih dahulu.";
            return;
        }

        status.textContent = "Menghitung tagihan...";

        try {
            const url = urlPreview +
                "?tanggal_bayar=" + encodeURIComponent(tanggal);

            const response = await fetch(url, {
                method: "GET",
                headers: {
                    "Accept": "application/json"
                },
                credentials: "same-origin",
                cache: "no-store"
            });

            if (!response.ok) {
                throw new Error("Gagal mengambil rincian tagihan.");
            }

            const data = await response.json();

            // Abaikan respons dari tanggal yang sudah tidak dipilih.
            if (permintaanSaatIni !== nomorPermintaan) {
                return;
            }

            tampilkanNominal(data);
            status.textContent =
                "Tagihan dihitung berdasarkan tanggal " + tanggal + ".";
        } catch (error) {
            if (permintaanSaatIni !== nomorPermintaan) {
                return;
            }

            status.textContent =
                "Rincian tagihan gagal dimuat. Silakan ubah tanggal atau muat ulang halaman.";

            Object.values(elemen).forEach(function (el) {
                el.textContent = "Tidak tersedia";
            });

            console.error("Pratinjau tagihan:", error);
        }
    }

    // Hitung saat halaman pertama kali dibuka.
    muatRincianTagihan();

    // Hitung ulang ketika tanggal pembayaran berubah.
    tanggalInput.addEventListener("change", muatRincianTagihan);
});