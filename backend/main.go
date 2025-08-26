// File: backend/main.go

package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// Struktur data untuk setiap item portofolio.
type PortfolioItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageUrl    string `json:"imageUrl"` 
	Category    string `json:"category"`
}

// ====================================================================
// GANTI SEMUA KODE 'var items' LAMA ANDA DENGAN KODE BARU DI BAWAH INI
// ====================================================================
var items = []PortfolioItem{
	// --- KATEGORI: Proyek Aplikasi ---
	{
		ID:          "proj-01", 
		Title:       "Aplikasi Kasir (Point of Sale)",
		Description: "Merancang dan membangun sistem POS dan manajemen inventaris dari awal menggunakan Go untuk backend dan React untuk frontend.",
		ImageUrl:    "proyek-kasir.png",
		Category:    "Proyek Aplikasi",
	},
	{
		ID:          "proj-02",
		Title:       "Website E-Commerce",
		Description: "Mengembangkan website e-commerce fungsional menggunakan framework Laravel, lengkap dengan UI/UX yang dirancang di Figma.",
		ImageUrl:    "sertifikat-js.png", // (Menggunakan gambar lain sebagai contoh, ganti jika ada yang lebih sesuai)
		Category:    "Proyek Aplikasi",
	},

	// --- Sertifikat ---
	{
		ID:          "cert-01",
		Title:       "AWS Security Fundamentals",
		Description: "Sertifikasi dari AWS yang memvalidasi pemahaman fundamental tentang keamanan di dalam ekosistem cloud AWS.",
		ImageUrl:    "sertifikat-aws-security.png",
		Category:    "Sertifikat",
	},
	{
		ID:          "cert-02",
		Title:       "Sertifikasi Pemrograman JavaScript",
		Description: "Menyelesaikan kelas dan submission dari CODEPOLITAN untuk memvalidasi kemampuan dasar pemrograman JavaScript.",
		ImageUrl:    "sertifikat-js.png",
		Category:    "Sertifikat",
	},
    {
		ID:          "cert-03",
		Title:       "Sertifikasi Pemrograman Java",
		Description: "Menyelesaikan kelas dan submission dari CODEPOLITAN untuk memvalidasi kemampuan dasar pemrograman Java.",
		ImageUrl:    "sertifikat-java.png",
		Category:    "Sertifikat",
	},
	{
		ID:          "cert-04",
		Title:       "Sertifikasi Pemrograman Python",
		Description: "Menyelesaikan kelas dan submission dari CODEPOLITAN untuk memvalidasi kemampuan dasar pemrograman Python.",
		ImageUrl:    "sertifikat-python.png",
		Category:    "Sertifikat",
	},
	{
		ID:          "cert-05",
		Title:       "Sertifikasi Pemrograman C++",
		Description: "Menyelesaikan kelas dan submission dari CODEPOLITAN untuk memvalidasi kemampuan dasar pemrograman C++.",
		ImageUrl:    "sertifikat-c.png",
		Category:    "Sertifikat",
	},

	// --- Kompetisi & Tes ---
	{
		ID:          "comp-01",
		Title:       "Uji Kemahiran Berbahasa Indonesia (UKBI)",
		Description: "Meraih predikat 'Sangat Unggul' dengan skor 571 dalam tes kemahiran berbahasa Indonesia.",
		ImageUrl:    "sertifikat-ukbi.png",
		Category:    "Kompetisi",
	},
	{
		ID:          "comp-02",
		Title:       "Test of English as a Foreign Language (TOEFL)",
		Description: "Mencapai skor 590 dalam tes TOEFL ITP, menunjukkan kemahiran berbahasa Inggris tingkat lanjut.",
		ImageUrl:    "sertifikat-toefl.png",
		Category:    "Kompetisi",
	},
}
// ====================================================================


// Handler untuk endpoint /api/portfolio
func getPortfolioItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	err := json.NewEncoder(w).Encode(items)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	http.HandleFunc("/api/portfolio", getPortfolioItems)

	log.Println("Server backend berjalan di http://localhost:8080")
	log.Println("Akses data di: http://localhost:8080/api/portfolio")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}