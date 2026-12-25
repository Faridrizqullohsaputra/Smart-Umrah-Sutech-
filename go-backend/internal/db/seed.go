package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"smart-umrah-go/internal/models"
)

func seed(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	pwHash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	pw := string(pwHash)
	now := time.Now()
	nowStr := now.Format("2006-01-02 15:04:05")

	// Admin account
	_, err = conn.Exec(`
		INSERT INTO users (name, email, password, phone, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"Administrator", "admin@smartumrah.test", pw, "081200000000", "admin", nowStr, nowStr,
	)
	if err != nil {
		return err
	}

	type seedPaket struct {
		nama, tipe, deskripsi, hotel, maskapai, tglBerangkat, lokasi string
		harga                                                        float64
		durasi                                                       int
		fasilitas                                                    []string
		itinerary                                                    []models.ItineraryItem
	}

	pakets := []seedPaket{
		{
			nama:         "Umrah Reguler",
			tipe:         "reguler",
			deskripsi:    "Paket umrah hemat dengan fasilitas lengkap untuk perjalanan ibadah yang nyaman.",
			harga:        25000000,
			durasi:       9,
			hotel:        "Bintang 2 & 3",
			maskapai:     "Garuda Indonesia",
			tglBerangkat: "15 Juni 2027",
			lokasi:       "Jakarta",
			fasilitas: []string{
				"Visa Umrah",
				"Makan & Minum",
				"Transportasi",
				"Asuransi Perjalanan",
				"Mutawif & Muthif",
				"Panduan & Edukasi",
			},
			itinerary: []models.ItineraryItem{
				{Day: "Hari 1", Title: "Keberangkatan dari Jakarta", Desc: "Kumpul di bandara, pemeriksaan dokumen dan boarding."},
				{Day: "Hari 2-3", Title: "Tiba di Jeddah & Makkah", Desc: "Perjalanan ke Makkah, check-in hotel, istirahat."},
				{Day: "Hari 4-6", Title: "Umrah di Makkah", Desc: "Umrah, thawaf, sa'i, dan aktivitas ibadah di Makkah."},
				{Day: "Hari 7-8", Title: "Perjalanan ke Madinah", Desc: "Ke Madinah, mengunjungi masjid dan ziarah."},
				{Day: "Hari 9", Title: "Pulang ke Jakarta", Desc: "Perjalanan balik, tiba di Indonesia."},
			},
		},
		{
			nama:         "Umrah Plus",
			tipe:         "plus",
			deskripsi:    "Paket umrah plus dengan hotel bintang 4 dan city tour eksklusif.",
			harga:        35000000,
			durasi:       12,
			hotel:        "Bintang 4",
			maskapai:     "Saudia Airlines",
			tglBerangkat: "20 Juli 2027",
			lokasi:       "Jakarta",
			fasilitas: []string{
				"Visa Umrah",
				"Makan & Minum",
				"Hotel Bintang 4",
				"City Tour Makkah & Madinah",
				"Mutawif & Muthif",
				"Bus AC",
				"Asuransi Perjalanan",
			},
			itinerary: []models.ItineraryItem{
				{Day: "Hari 1", Title: "Keberangkatan dari Jakarta", Desc: "Kumpul di bandara, boarding dengan Saudia Airlines."},
				{Day: "Hari 2-3", Title: "Tiba di Jeddah & Makkah", Desc: "Perjalanan ke Makkah, check-in hotel bintang 4."},
				{Day: "Hari 4-7", Title: "Umrah di Makkah", Desc: "Umrah, thawaf, sa'i, city tour, dan aktivitas spiritual."},
				{Day: "Hari 8-11", Title: "Madinah & Wisata", Desc: "Madinah, ziarah, city tour, dan liburan."},
				{Day: "Hari 12", Title: "Pulang ke Jakarta", Desc: "Perjalanan balik dengan istirahat, tiba di Indonesia."},
			},
		},
		{
			nama:         "Umrah VIP",
			tipe:         "vip",
			deskripsi:    "Paket umrah premium eksklusif dengan hotel bintang 5 dan layanan VIP.",
			harga:        50000000,
			durasi:       15,
			hotel:        "Bintang 5",
			maskapai:     "Qatar Airways",
			tglBerangkat: "20 Maret 2027",
			lokasi:       "Jakarta",
			fasilitas: []string{
				"Visa Umrah",
				"Tiket Pesawat Business Class",
				"Hotel Bintang 5",
				"Makanan Buffet Internasional",
				"Transportasi VIP",
				"Tour Guide Pribadi",
				"City Tour Eksklusif",
			},
			itinerary: []models.ItineraryItem{
				{Day: "Hari 1", Title: "Keberangkatan Premium", Desc: "Lounge khusus, business class boarding."},
				{Day: "Hari 2-3", Title: "Arrival di Luxury Hotel", Desc: "Hotel 5 bintang mewah, welcome dinner."},
				{Day: "Hari 4-8", Title: "Umrah Lengkap", Desc: "Umrah, aktivitas spiritual, luxury city tour."},
				{Day: "Hari 9-12", Title: "Madinah Eksklusif", Desc: "Hotel bintang 5, tour pribadi, wellness."},
				{Day: "Hari 13-15", Title: "Relaksasi & Pulang", Desc: "Spa, shopping, business class return."},
			},
		},
	}

	paketIDs := make([]int64, 0, len(pakets))
	paketHarga := make([]float64, 0, len(pakets))
	for _, p := range pakets {
		fasJSON, _ := json.Marshal(p.fasilitas)
		itiJSON, _ := json.Marshal(p.itinerary)
		res, err := conn.Exec(`
			INSERT INTO paket_umrahs (nama, tipe, deskripsi, harga, durasi, hotel, maskapai, tanggal_berangkat, lokasi_keberangkatan, fasilitas, itinerary, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'aktif', ?, ?)`,
			p.nama, p.tipe, p.deskripsi, p.harga, p.durasi, p.hotel, p.maskapai, p.tglBerangkat, p.lokasi, string(fasJSON), string(itiJSON), nowStr, nowStr,
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		paketIDs = append(paketIDs, id)
		paketHarga = append(paketHarga, p.harga)
	}

	jamaahSeed := [][4]string{
		{"Siti Aminah", "siti.aminah@email.com", "08123456789", "perempuan"},
		{"Ahmad Fauzi", "ahmad.fauzi@email.com", "08234567890", "laki-laki"},
		{"Fatimah Zahra", "fatimah.zahra@email.com", "08345678901", "perempuan"},
		{"Muhammad Riski", "m.riski@email.com", "08456789012", "laki-laki"},
		{"Khadijah Brini", "khadijah.brini@email.com", "08567890123", "perempuan"},
		{"Nurdin Saleh", "nurdin.saleh@email.com", "08678901234", "laki-laki"},
		{"Aisha Muhammad", "aisha.m@email.com", "08789012345", "perempuan"},
		{"Budi Santoso", "budi.santoso@email.com", "08890123456", "laki-laki"},
		{"Nuraeni Pratiwi", "nuraeni.p@email.com", "08901234567", "perempuan"},
		{"Hassan Ali", "hassan.ali@email.com", "09012345678", "laki-laki"},
	}

	for i, d := range jamaahSeed {
		nama, email, telepon, jk := d[0], d[1], d[2], d[3]
		isVerified := i < 7
		statusVerif := "belum"
		statusDaftar := "pending"
		var pasport sql.NullString
		if isVerified {
			statusVerif = "terverifikasi"
			statusDaftar = "aktif"
			pasport = sql.NullString{String: fmt.Sprintf("A%07d", i+1), Valid: true}
		}

		resUser, err := conn.Exec(`
			INSERT INTO users (name, email, password, phone, role, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'jamaah', ?, ?)`,
			nama, email, pw, telepon, nowStr, nowStr,
		)
		if err != nil {
			return err
		}
		userID, _ := resUser.LastInsertId()

		tglLahir := now.AddDate(-(30 + i), 0, 0).Format("2006-01-02")
		nik := fmt.Sprintf("31750%011d", i+1)
		alamat := fmt.Sprintf("Jl. Contoh No. %d, Jakarta", i+1)

		resJamaah, err := conn.Exec(`
			INSERT INTO jamaahs (user_id, nama, email, telepon, nik, tempat_lahir, tanggal_lahir, jenis_kelamin, pasport, alamat, status_verifikasi, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 'Jakarta', ?, ?, ?, ?, ?, ?, ?)`,
			userID, nama, email, telepon, nik, tglLahir, jk, pasport, alamat, statusVerif, nowStr, nowStr,
		)
		if err != nil {
			return err
		}
		jamaahID, _ := resJamaah.LastInsertId()

		tglDaftar := now.AddDate(0, 0, -i*5)
		pIdx := i % 3
		resDaftar, err := conn.Exec(`
			INSERT INTO pendaftarans (jamaah_id, paket_umrah_id, tanggal_pendaftaran, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`,
			jamaahID, paketIDs[pIdx], tglDaftar.Format("2006-01-02"), statusDaftar, nowStr, nowStr,
		)
		if err != nil {
			return err
		}
		daftarID, _ := resDaftar.LastInsertId()

		if isVerified {
			biayaAdmin := 250000.0
			jumlah := paketHarga[pIdx]
			total := jumlah + biayaAdmin
			tglBayar := tglDaftar.AddDate(0, 0, 1).Format("2006-01-02")
			_, err = conn.Exec(`
				INSERT INTO pembayarans (pendaftaran_id, metode, jumlah, biaya_admin, total, tanggal_bayar, status, created_at, updated_at)
				VALUES (?, 'Transfer Bank BCA', ?, ?, ?, ?, 'terverifikasi', ?, ?)`,
				daftarID, jumlah, biayaAdmin, total, tglBayar, nowStr, nowStr,
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
