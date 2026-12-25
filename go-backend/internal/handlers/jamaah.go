package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"smart-umrah-go/internal/invoice"
	"smart-umrah-go/internal/middleware"
	"smart-umrah-go/internal/models"
)

const biayaAdminDefault = 250000.0

func (a *App) JamaahDashboard(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	jamaah, _ := a.getJamaahByUserID(user.ID)
	pakets, _ := a.getAktifPakets(0)

	var pendaftaranAktif *models.Pendaftaran
	var riwayat []models.Pendaftaran

	if jamaah != nil {
		pendaftaranAktif = a.getLatestPendaftaranForJamaah(jamaah.ID, 0)
		rows, err := a.DB.Query(`SELECT id, jamaah_id, paket_umrah_id, tanggal_pendaftaran, status, catatan, created_at, updated_at
			FROM pendaftarans WHERE jamaah_id = ? ORDER BY id DESC LIMIT 5`, jamaah.ID)
		if err == nil {
			for rows.Next() {
				var pd models.Pendaftaran
				var tgl, cat, c, u sql.NullString
				if err := rows.Scan(&pd.ID, &pd.JamaahID, &pd.PaketUmrahID, &tgl, &pd.Status, &cat, &c, &u); err == nil {
					pd.TanggalPendaftaran = parseTime(tgl)
					pd.Catatan = cat.String
					pd.CreatedAt = parseTime(c)
					pd.UpdatedAt = parseTime(u)
					riwayat = append(riwayat, pd)
				}
			}
			rows.Close()
		}
		for i := range riwayat {
			if pkt, err := a.getPaketByID(riwayat[i].PaketUmrahID, false); err == nil {
				riwayat[i].PaketUmrah = pkt
			}
			riwayat[i].PembayaranTerakhir = a.getLatestPembayaran(riwayat[i].ID)
		}
	}

	data := struct {
		ViewData
		Jamaah           *models.Jamaah
		PendaftaranAktif *models.Pendaftaran
		Pakets           []models.PaketUmrah
		Riwayat          []models.Pendaftaran
	}{
		ViewData:         a.baseView(w, r, "Dashboard Jamaah"),
		Jamaah:           jamaah,
		PendaftaranAktif: pendaftaranAktif,
		Pakets:           pakets,
		Riwayat:          riwayat,
	}
	a.Renderer.Render(w, "jamaah/dashboard", data)
}

func (a *App) JamaahPaketDetail(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	paket, err := a.getPaketByID(id, true)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	pakets, _ := a.getAktifPakets(0)
	var others []models.PaketUmrah
	for _, p := range pakets {
		if p.ID != paket.ID {
			others = append(others, p)
		}
	}

	data := struct {
		ViewData
		Paket  *models.PaketUmrah
		Others []models.PaketUmrah
	}{
		ViewData: a.baseView(w, r, "Detail Paket - "+paket.Nama),
		Paket:    paket,
		Others:   others,
	}
	a.Renderer.Render(w, "jamaah/paket-detail", data)
}

func (a *App) ShowPendaftaran(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	paket, err := a.getPaketByID(id, true)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	user := middleware.GetUser(r)
	jamaah, _ := a.getJamaahByUserID(user.ID)
	sess := middleware.GetSession(r)
	draft := sess.GetStringMap(fmt.Sprintf("pendaftaran_draft.%d", id))

	var pendaftaran *models.Pendaftaran
	if jamaah != nil {
		pendaftaran = a.getLatestPendaftaranForJamaah(jamaah.ID, paket.ID)
	}

	data := struct {
		ViewData
		Paket       *models.PaketUmrah
		Draft       map[string]string
		Pendaftaran *models.Pendaftaran
		Jamaah      *models.Jamaah
	}{
		ViewData:    a.baseView(w, r, "Pendaftaran - "+paket.Nama),
		Paket:       paket,
		Draft:       draft,
		Pendaftaran: pendaftaran,
		Jamaah:      jamaah,
	}
	a.Renderer.Render(w, "jamaah/pendaftaran", data)
}

func (a *App) SaveDraftPendaftaran(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	paket, err := a.getPaketByID(id, true)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	fields := []string{"fullName", "nik", "birthPlace", "birthDate", "gender", "phone", "email", "passport", "address"}
	draft := map[string]string{}
	for _, f := range fields {
		draft[f] = r.FormValue(f)
	}
	sess := middleware.GetSession(r)
	sess.Set(fmt.Sprintf("pendaftaran_draft.%d", paket.ID), draft)
	sess.SetFlash("status", "Draft pendaftaran berhasil disimpan. Anda dapat melanjutkan kapan saja.")
	_ = a.Sessions.Save(w, sess)
	http.Redirect(w, r, fmt.Sprintf("/pendaftaran/%d", paket.ID), http.StatusSeeOther)
}

func (a *App) SubmitPendaftaran(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	paket, err := a.getPaketByID(id, true)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	user := middleware.GetUser(r)

	fullName := strings.TrimSpace(r.FormValue("fullName"))
	nik := strings.TrimSpace(r.FormValue("nik"))
	birthPlace := strings.TrimSpace(r.FormValue("birthPlace"))
	birthDate := strings.TrimSpace(r.FormValue("birthDate"))
	gender := strings.TrimSpace(r.FormValue("gender"))
	phone := strings.TrimSpace(r.FormValue("phone"))
	email := strings.TrimSpace(r.FormValue("email"))
	passport := strings.TrimSpace(r.FormValue("passport"))
	address := strings.TrimSpace(r.FormValue("address"))

	old := map[string]string{
		"fullName": fullName, "nik": nik, "birthPlace": birthPlace, "birthDate": birthDate,
		"gender": gender, "phone": phone, "email": email, "passport": passport, "address": address,
	}

	var errs []string
	if fullName == "" {
		errs = append(errs, "Nama lengkap wajib diisi.")
	}
	if nik == "" {
		errs = append(errs, "NIK wajib diisi.")
	}
	if birthPlace == "" {
		errs = append(errs, "Tempat lahir wajib diisi.")
	}
	if _, err := time.Parse("2006-01-02", birthDate); err != nil {
		errs = append(errs, "Tanggal lahir tidak valid.")
	}
	if gender != "L" && gender != "P" {
		errs = append(errs, "Jenis kelamin wajib dipilih.")
	}
	if phone == "" {
		errs = append(errs, "Nomor handphone wajib diisi.")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		errs = append(errs, "Format email tidak valid.")
	}
	if address == "" {
		errs = append(errs, "Alamat lengkap wajib diisi.")
	}

	fotoPaspor, err := saveUploadedImage(r, "file_passport", a.Config.UploadDir, "dokumen", 2<<20)
	if err != nil {
		errs = append(errs, err.Error())
	}
	fotoKTP, err := saveUploadedImage(r, "file_photo", a.Config.UploadDir, "dokumen", 2<<20)
	if err != nil {
		errs = append(errs, err.Error())
	}

	target := fmt.Sprintf("/pendaftaran/%d", paket.ID)
	if len(errs) > 0 {
		a.redirectWithErrors(w, r, target, errs, old)
		return
	}

	jenisKelamin := "laki-laki"
	if gender == "P" {
		jenisKelamin = "perempuan"
	}

	nowStr := time.Now().Format("2006-01-02 15:04:05")
	jamaah, _ := a.getJamaahByUserID(user.ID)
	var jamaahID int64

	if jamaah != nil {
		jamaahID = jamaah.ID
		fp := jamaah.FotoPaspor
		if fotoPaspor != "" {
			fp = fotoPaspor
		}
		fk := jamaah.FotoKTP
		if fotoKTP != "" {
			fk = fotoKTP
		}
		_, err = a.DB.Exec(`UPDATE jamaahs SET nama=?, nik=?, tempat_lahir=?, tanggal_lahir=?, jenis_kelamin=?, telepon=?, email=?, pasport=?, alamat=?, foto_paspor=?, foto_ktp=?, status_verifikasi='belum', updated_at=? WHERE id=?`,
			fullName, nik, birthPlace, birthDate, jenisKelamin, phone, email, passport, address, fp, fk, nowStr, jamaahID)
	} else {
		var res interface{ LastInsertId() (int64, error) }
		res, err = a.DB.Exec(`INSERT INTO jamaahs (user_id, nama, nik, tempat_lahir, tanggal_lahir, jenis_kelamin, telepon, email, pasport, alamat, foto_paspor, foto_ktp, status_verifikasi, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'belum', ?, ?)`,
			user.ID, fullName, nik, birthPlace, birthDate, jenisKelamin, phone, email, passport, address, fotoPaspor, fotoKTP, nowStr, nowStr)
		if err == nil {
			jamaahID, _ = res.LastInsertId()
		}
	}
	if err != nil {
		a.redirectWithErrors(w, r, target, []string{"Gagal menyimpan data jamaah."}, old)
		return
	}

	_, err = a.DB.Exec(`INSERT INTO pendaftarans (jamaah_id, paket_umrah_id, tanggal_pendaftaran, status, created_at, updated_at) VALUES (?, ?, ?, 'pending', ?, ?)`,
		jamaahID, paket.ID, time.Now().Format("2006-01-02"), nowStr, nowStr)
	if err != nil {
		a.redirectWithErrors(w, r, target, []string{"Gagal membuat pendaftaran."}, old)
		return
	}

	sess := middleware.GetSession(r)
	sess.Delete(fmt.Sprintf("pendaftaran_draft.%d", paket.ID))
	sess.SetFlash("status", "Data pendaftaran berhasil dikirim. Lanjutkan ke pembayaran.")
	_ = a.Sessions.Save(w, sess)

	http.Redirect(w, r, fmt.Sprintf("/pembayaran/%d", paket.ID), http.StatusSeeOther)
}

func (a *App) ShowPembayaran(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	paket, err := a.getPaketByID(id, true)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	user := middleware.GetUser(r)
	jamaah, _ := a.getJamaahByUserID(user.ID)
	var pendaftaran *models.Pendaftaran
	if jamaah != nil {
		pendaftaran = a.getLatestPendaftaranForJamaah(jamaah.ID, paket.ID)
	}
	if pendaftaran == nil {
		a.redirectWithFlash(w, r, fmt.Sprintf("/pendaftaran/%d", paket.ID), "error", "Silakan lengkapi data pendaftaran terlebih dahulu.")
		return
	}

	data := struct {
		ViewData
		Paket       *models.PaketUmrah
		Pendaftaran *models.Pendaftaran
		BiayaAdmin  float64
		Total       float64
	}{
		ViewData:    a.baseView(w, r, "Pembayaran - "+paket.Nama),
		Paket:       paket,
		Pendaftaran: pendaftaran,
		BiayaAdmin:  biayaAdminDefault,
		Total:       paket.Harga + biayaAdminDefault,
	}
	a.Renderer.Render(w, "jamaah/pembayaran", data)
}

func (a *App) ConfirmPembayaran(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	paket, err := a.getPaketByID(id, true)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	user := middleware.GetUser(r)
	jamaah, _ := a.getJamaahByUserID(user.ID)
	var pendaftaran *models.Pendaftaran
	if jamaah != nil {
		pendaftaran = a.getLatestPendaftaranForJamaah(jamaah.ID, paket.ID)
	}
	if pendaftaran == nil {
		a.redirectWithFlash(w, r, fmt.Sprintf("/pendaftaran/%d", paket.ID), "error", "Silakan lengkapi data pendaftaran terlebih dahulu.")
		return
	}

	method := strings.TrimSpace(r.FormValue("payment_method"))
	if method == "" {
		a.redirectWithErrors(w, r, fmt.Sprintf("/pembayaran/%d", paket.ID), []string{"Pilih metode pembayaran."}, nil)
		return
	}

	bukti, err := saveUploadedImage(r, "proof", a.Config.UploadDir, "bukti-pembayaran", 5<<20)
	if err != nil {
		a.redirectWithErrors(w, r, fmt.Sprintf("/pembayaran/%d", paket.ID), []string{err.Error()}, nil)
		return
	}

	jumlah := paket.Harga
	total := jumlah + biayaAdminDefault
	now := time.Now()
	res, err := a.DB.Exec(`INSERT INTO pembayarans (pendaftaran_id, metode, jumlah, biaya_admin, total, bukti_pembayaran, tanggal_bayar, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'menunggu', ?, ?)`,
		pendaftaran.ID, method, jumlah, biayaAdminDefault, total, bukti, now.Format("2006-01-02"), now.Format("2006-01-02 15:04:05"), now.Format("2006-01-02 15:04:05"))
	if err != nil {
		a.redirectWithErrors(w, r, fmt.Sprintf("/pembayaran/%d", paket.ID), []string{"Gagal menyimpan pembayaran."}, nil)
		return
	}
	pembayaranID, _ := res.LastInsertId()

	_, _ = a.DB.Exec(`UPDATE pendaftarans SET status = 'aktif', updated_at = ? WHERE id = ?`, now.Format("2006-01-02 15:04:05"), pendaftaran.ID)

	a.redirectWithFlash(w, r, fmt.Sprintf("/pembayaran/%d/status/%d", paket.ID, pembayaranID), "status", "Bukti pembayaran berhasil dikirim. Menunggu verifikasi admin.")
}

func (a *App) StatusPembayaran(w http.ResponseWriter, r *http.Request) {
	paketID, err1 := strconv.ParseInt(r.PathValue("id"), 10, 64)
	pembayaranID, err2 := strconv.ParseInt(r.PathValue("pembayaran"), 10, 64)
	if err1 != nil || err2 != nil {
		http.NotFound(w, r)
		return
	}
	paket, err := a.getPaketByID(paketID, false)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	pembayaran, err := a.getPembayaranWithRelations(pembayaranID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	user := middleware.GetUser(r)
	jamaah, _ := a.getJamaahByUserID(user.ID)
	if jamaah == nil || pembayaran.Pendaftaran == nil || pembayaran.Pendaftaran.JamaahID != jamaah.ID {
		http.Error(w, "Anda tidak memiliki akses ke status pembayaran ini.", http.StatusForbidden)
		return
	}

	data := struct {
		ViewData
		Paket      *models.PaketUmrah
		Pembayaran *models.Pembayaran
	}{
		ViewData:   a.baseView(w, r, "Status Pembayaran"),
		Paket:      paket,
		Pembayaran: pembayaran,
	}
	a.Renderer.Render(w, "jamaah/status-pembayaran", data)
}

func (a *App) JamaahInvoice(w http.ResponseWriter, r *http.Request) {
	pembayaranID, err := strconv.ParseInt(r.PathValue("pembayaran"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	pembayaran, err := a.getPembayaranWithRelations(pembayaranID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	user := middleware.GetUser(r)
	jamaah, _ := a.getJamaahByUserID(user.ID)
	if jamaah == nil || pembayaran.Pendaftaran == nil || pembayaran.Pendaftaran.JamaahID != jamaah.ID {
		http.Error(w, "Anda tidak memiliki akses ke invoice ini.", http.StatusForbidden)
		return
	}

	pdfBytes, filename, err := invoice.GeneratePembayaranPDF(pembayaran)
	if err != nil {
		http.Error(w, "Gagal membuat invoice PDF", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	_, _ = w.Write(pdfBytes)
}
