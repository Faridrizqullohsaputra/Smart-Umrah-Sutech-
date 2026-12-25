package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"smart-umrah-go/internal/export"
	"smart-umrah-go/internal/invoice"
	"smart-umrah-go/internal/models"
)

func (a *App) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	a.renderAdminDashboard(w, r, "", "/admin/dashboard")
}

func (a *App) AdminDashboardSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	a.renderAdminDashboard(w, r, q, "/admin/dashboard/search")
}

func (a *App) renderAdminDashboard(w http.ResponseWriter, r *http.Request, search, basePath string) {
	var totalJamaah, paketAktif, belumVerifikasi, sudahVerifikasi, pendaftaranPending int
	var pendapatan float64

	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM jamaahs`).Scan(&totalJamaah)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM paket_umrahs WHERE status = 'aktif'`).Scan(&paketAktif)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM jamaahs WHERE status_verifikasi = 'belum'`).Scan(&belumVerifikasi)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM jamaahs WHERE status_verifikasi = 'terverifikasi'`).Scan(&sudahVerifikasi)
	_ = a.DB.QueryRow(`SELECT COALESCE(SUM(total), 0) FROM pembayarans WHERE status = 'terverifikasi'`).Scan(&pendapatan)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM pendaftarans WHERE status = 'pending'`).Scan(&pendaftaranPending)

	page := parsePage(r)
	perPage := 10
	offset := (page - 1) * perPage

	where := ""
	var args []any
	if search != "" {
		like := "%" + search + "%"
		where = "WHERE nama LIKE ? OR email LIKE ? OR telepon LIKE ?"
		args = append(args, like, like, like)
	}

	var filteredTotal int
	_ = a.DB.QueryRow("SELECT COUNT(*) FROM jamaahs "+where, args...).Scan(&filteredTotal)

	qArgs := append(append([]any{}, args...), perPage, offset)
	rows, err := a.DB.Query(`SELECT id, user_id, nama, email, telepon, nik, tempat_lahir, tanggal_lahir, jenis_kelamin, pasport, tanggal_paspor, alamat, foto_ktp, foto_paspor, foto, status_verifikasi, created_at, updated_at
		FROM jamaahs `+where+` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, qArgs...)
	var recent []models.Jamaah
	if err == nil {
		for rows.Next() {
			j, err := a.scanJamaah(rows)
			if err == nil {
				recent = append(recent, *j)
			}
		}
		rows.Close()
	}
	for i := range recent {
		recent[i].LastPendaftaran = a.getLatestPendaftaranForJamaah(recent[i].ID, 0)
	}

	data := struct {
		ViewData
		TotalJamaah        int
		PaketAktif         int
		BelumVerifikasi    int
		SudahVerifikasi    int
		Pendapatan         float64
		PendaftaranPending int
		RecentJamaah       []models.Jamaah
		Pagination         models.Pagination
		Search             string
	}{
		ViewData:           a.baseView(w, r, "Dashboard Admin"),
		TotalJamaah:        totalJamaah,
		PaketAktif:         paketAktif,
		BelumVerifikasi:    belumVerifikasi,
		SudahVerifikasi:    sudahVerifikasi,
		Pendapatan:         pendapatan,
		PendaftaranPending: pendaftaranPending,
		RecentJamaah:       recent,
		Pagination:         buildPagination(basePath, r.URL.Query(), page, perPage, filteredTotal),
		Search:             search,
	}
	a.Renderer.Render(w, "admin/dashboard", data)
}

func (a *App) AdminJamaahIndex(w http.ResponseWriter, r *http.Request) {
	a.renderAdminJamaahList(w, r, false)
}

func (a *App) AdminBelumVerifikasi(w http.ResponseWriter, r *http.Request) {
	a.renderAdminJamaahList(w, r, true)
}

func (a *App) renderAdminJamaahList(w http.ResponseWriter, r *http.Request, onlyUnverified bool) {
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	page := parsePage(r)
	perPage := 12
	offset := (page - 1) * perPage

	var conds []string
	var args []any
	if onlyUnverified {
		conds = append(conds, "status_verifikasi = 'belum'")
	}
	if search != "" {
		like := "%" + search + "%"
		if onlyUnverified {
			conds = append(conds, "(nama LIKE ? OR email LIKE ? OR telepon LIKE ?)")
			args = append(args, like, like, like)
		} else {
			conds = append(conds, "(nama LIKE ? OR email LIKE ? OR telepon LIKE ? OR nik LIKE ?)")
			args = append(args, like, like, like, like)
		}
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var totalFiltered, totalJamaah, belumVerifikasi int
	_ = a.DB.QueryRow("SELECT COUNT(*) FROM jamaahs "+where, args...).Scan(&totalFiltered)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM jamaahs`).Scan(&totalJamaah)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM jamaahs WHERE status_verifikasi = 'belum'`).Scan(&belumVerifikasi)

	qArgs := append(append([]any{}, args...), perPage, offset)
	rows, err := a.DB.Query(`SELECT id, user_id, nama, email, telepon, nik, tempat_lahir, tanggal_lahir, jenis_kelamin, pasport, tanggal_paspor, alamat, foto_ktp, foto_paspor, foto, status_verifikasi, created_at, updated_at
		FROM jamaahs `+where+` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, qArgs...)
	var list []models.Jamaah
	if err == nil {
		for rows.Next() {
			j, err := a.scanJamaah(rows)
			if err == nil {
				list = append(list, *j)
			}
		}
		rows.Close()
	}
	for i := range list {
		list[i].LastPendaftaran = a.getLatestPendaftaranForJamaah(list[i].ID, 0)
	}

	basePath := "/admin/jamaah"
	tmpl := "admin/jamaah"
	title := "Daftar Jamaah"
	if onlyUnverified {
		basePath = "/admin/belum-verifikasi"
		tmpl = "admin/belum-verifikasi"
		title = "Belum Terverifikasi"
	}

	data := struct {
		ViewData
		Jamaah          []models.Jamaah
		TotalJamaah     int
		BelumVerifikasi int
		Search          string
		Pagination      models.Pagination
	}{
		ViewData:        a.baseView(w, r, title),
		Jamaah:          list,
		TotalJamaah:     totalJamaah,
		BelumVerifikasi: belumVerifikasi,
		Search:          search,
		Pagination:      buildPagination(basePath, r.URL.Query(), page, perPage, totalFiltered),
	}
	a.Renderer.Render(w, tmpl, data)
}

func (a *App) AdminJamaahDetail(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	jamaah, err := a.getJamaahByID(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	pendaftaran := a.getLatestPendaftaranForJamaah(jamaah.ID, 0)
	var paket *models.PaketUmrah
	var pembayaran *models.Pembayaran
	if pendaftaran != nil {
		paket = pendaftaran.PaketUmrah
		pembayaran = pendaftaran.PembayaranTerakhir
	}

	data := struct {
		ViewData
		Jamaah      *models.Jamaah
		Pendaftaran *models.Pendaftaran
		Paket       *models.PaketUmrah
		Pembayaran  *models.Pembayaran
	}{
		ViewData:    a.baseView(w, r, "Detail Jamaah"),
		Jamaah:      jamaah,
		Pendaftaran: pendaftaran,
		Paket:       paket,
		Pembayaran:  pembayaran,
	}
	a.Renderer.Render(w, "admin/jamaah-detail", data)
}

func (a *App) AdminJamaahUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	nama := strings.TrimSpace(r.FormValue("nama"))
	if nama == "" {
		a.redirectWithFlash(w, r, fmt.Sprintf("/admin/jamaah/%d", id), "error", "Nama jamaah wajib diisi.")
		return
	}
	jk := strings.TrimSpace(r.FormValue("jenis_kelamin"))
	var jkVal sql.NullString
	if jk == "laki-laki" || jk == "perempuan" {
		jkVal = sql.NullString{String: jk, Valid: true}
	}
	_, err = a.DB.Exec(`UPDATE jamaahs SET nama=?, email=?, telepon=?, nik=?, tempat_lahir=?, tanggal_lahir=?, jenis_kelamin=?, pasport=?, alamat=?, updated_at=? WHERE id=?`,
		nama,
		strings.TrimSpace(r.FormValue("email")),
		strings.TrimSpace(r.FormValue("telepon")),
		strings.TrimSpace(r.FormValue("nik")),
		strings.TrimSpace(r.FormValue("tempat_lahir")),
		strings.TrimSpace(r.FormValue("tanggal_lahir")),
		jkVal,
		strings.TrimSpace(r.FormValue("pasport")),
		strings.TrimSpace(r.FormValue("alamat")),
		time.Now().Format("2006-01-02 15:04:05"),
		id,
	)
	if err != nil {
		a.redirectWithFlash(w, r, fmt.Sprintf("/admin/jamaah/%d", id), "error", "Gagal memperbarui data jamaah.")
		return
	}
	a.redirectWithFlash(w, r, fmt.Sprintf("/admin/jamaah/%d", id), "success", "Data jamaah berhasil diperbarui.")
}

func (a *App) AdminJamaahVerify(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	status := r.FormValue("status_verifikasi")
	if status != "belum" && status != "terverifikasi" && status != "ditolak" {
		a.redirectWithFlash(w, r, fmt.Sprintf("/admin/jamaah/%d", id), "error", "Status verifikasi tidak valid.")
		return
	}
	_, err = a.DB.Exec(`UPDATE jamaahs SET status_verifikasi=?, updated_at=? WHERE id=?`,
		status, time.Now().Format("2006-01-02 15:04:05"), id)
	if err != nil {
		a.redirectWithFlash(w, r, "/admin/jamaah", "error", "Gagal memperbarui status verifikasi.")
		return
	}
	back := r.Referer()
	if back == "" {
		back = fmt.Sprintf("/admin/jamaah/%d", id)
	}
	a.redirectWithFlash(w, r, back, "success", "Status verifikasi jamaah berhasil diperbarui.")
}

func (a *App) AdminJamaahDestroy(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_, _ = a.DB.Exec(`DELETE FROM jamaahs WHERE id = ?`, id)
	a.redirectWithFlash(w, r, "/admin/jamaah", "success", "Jamaah berhasil dihapus.")
}

func (a *App) AdminPaketIndex(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	page := parsePage(r)
	perPage := 12
	offset := (page - 1) * perPage

	where := ""
	var args []any
	if search != "" {
		like := "%" + search + "%"
		where = "WHERE nama LIKE ? OR tipe LIKE ?"
		args = append(args, like, like)
	}

	var total int
	_ = a.DB.QueryRow("SELECT COUNT(*) FROM paket_umrahs "+where, args...).Scan(&total)

	qArgs := append(append([]any{}, args...), perPage, offset)
	rows, err := a.DB.Query(`SELECT id, nama, tipe, deskripsi, harga, durasi, hotel, maskapai, tanggal_berangkat, lokasi_keberangkatan, fasilitas, itinerary, image, status, created_at, updated_at
		FROM paket_umrahs `+where+` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, qArgs...)
	var pakets []models.PaketUmrah
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			p, err := a.scanPaket(rows)
			if err == nil {
				pakets = append(pakets, *p)
			}
		}
	}

	data := struct {
		ViewData
		Pakets     []models.PaketUmrah
		Search     string
		Pagination models.Pagination
	}{
		ViewData:   a.baseView(w, r, "Kelola Paket Umrah"),
		Pakets:     pakets,
		Search:     search,
		Pagination: buildPagination("/admin/paket", r.URL.Query(), page, perPage, total),
	}
	a.Renderer.Render(w, "admin/paket", data)
}

func parseFasilitasLines(raw string) sql.NullString {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return sql.NullString{}
	}
	b, _ := json.Marshal(out)
	return sql.NullString{String: string(b), Valid: true}
}

func parseItineraryLines(raw string) sql.NullString {
	var out []models.ItineraryItem
	idx := 0
	for _, line := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		idx++
		parts := strings.SplitN(t, "|", 3)
		for len(parts) < 3 {
			parts = append(parts, "")
		}
		day := strings.TrimSpace(parts[0])
		if day == "" {
			day = fmt.Sprintf("Hari %d", idx)
		}
		out = append(out, models.ItineraryItem{
			Day:   day,
			Title: strings.TrimSpace(parts[1]),
			Desc:  strings.TrimSpace(parts[2]),
		})
	}
	if len(out) == 0 {
		return sql.NullString{}
	}
	b, _ := json.Marshal(out)
	return sql.NullString{String: string(b), Valid: true}
}

func (a *App) AdminPaketStore(w http.ResponseWriter, r *http.Request) {
	nama := strings.TrimSpace(r.FormValue("nama"))
	tipe := r.FormValue("tipe")
	status := r.FormValue("status")
	harga, errH := strconv.ParseFloat(r.FormValue("harga"), 64)
	durasi, errD := strconv.Atoi(r.FormValue("durasi"))

	if nama == "" || (tipe != "reguler" && tipe != "plus" && tipe != "vip") || (status != "aktif" && status != "nonaktif") || errH != nil || harga < 0 || errD != nil || durasi < 1 {
		a.redirectWithFlash(w, r, "/admin/paket", "error", "Data paket tidak valid.")
		return
	}

	nowStr := time.Now().Format("2006-01-02 15:04:05")
	_, err := a.DB.Exec(`INSERT INTO paket_umrahs (nama, tipe, deskripsi, harga, durasi, hotel, maskapai, tanggal_berangkat, lokasi_keberangkatan, fasilitas, itinerary, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		nama, tipe,
		strings.TrimSpace(r.FormValue("deskripsi")),
		harga, durasi,
		strings.TrimSpace(r.FormValue("hotel")),
		strings.TrimSpace(r.FormValue("maskapai")),
		strings.TrimSpace(r.FormValue("tanggal_berangkat")),
		strings.TrimSpace(r.FormValue("lokasi_keberangkatan")),
		parseFasilitasLines(r.FormValue("fasilitas")),
		parseItineraryLines(r.FormValue("itinerary")),
		status, nowStr, nowStr,
	)
	if err != nil {
		a.redirectWithFlash(w, r, "/admin/paket", "error", "Gagal menambahkan paket umrah.")
		return
	}
	a.redirectWithFlash(w, r, "/admin/paket", "success", "Paket umrah berhasil ditambahkan.")
}

func (a *App) AdminPaketUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	nama := strings.TrimSpace(r.FormValue("nama"))
	tipe := r.FormValue("tipe")
	status := r.FormValue("status")
	harga, errH := strconv.ParseFloat(r.FormValue("harga"), 64)
	durasi, errD := strconv.Atoi(r.FormValue("durasi"))

	if nama == "" || (tipe != "reguler" && tipe != "plus" && tipe != "vip") || (status != "aktif" && status != "nonaktif") || errH != nil || harga < 0 || errD != nil || durasi < 1 {
		a.redirectWithFlash(w, r, "/admin/paket", "error", "Data paket tidak valid.")
		return
	}

	_, err = a.DB.Exec(`UPDATE paket_umrahs SET nama=?, tipe=?, deskripsi=?, harga=?, durasi=?, hotel=?, maskapai=?, tanggal_berangkat=?, lokasi_keberangkatan=?, fasilitas=?, status=?, updated_at=? WHERE id=?`,
		nama, tipe,
		strings.TrimSpace(r.FormValue("deskripsi")),
		harga, durasi,
		strings.TrimSpace(r.FormValue("hotel")),
		strings.TrimSpace(r.FormValue("maskapai")),
		strings.TrimSpace(r.FormValue("tanggal_berangkat")),
		strings.TrimSpace(r.FormValue("lokasi_keberangkatan")),
		parseFasilitasLines(r.FormValue("fasilitas")),
		status, time.Now().Format("2006-01-02 15:04:05"), id,
	)
	if err != nil {
		a.redirectWithFlash(w, r, "/admin/paket", "error", "Gagal memperbarui paket umrah.")
		return
	}
	a.redirectWithFlash(w, r, "/admin/paket", "success", "Paket umrah berhasil diperbarui.")
}

func (a *App) AdminPaketDestroy(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_, _ = a.DB.Exec(`DELETE FROM paket_umrahs WHERE id = ?`, id)
	a.redirectWithFlash(w, r, "/admin/paket", "success", "Paket umrah berhasil dihapus.")
}

func (a *App) AdminPendaftaranIndex(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	page := parsePage(r)
	perPage := 12
	offset := (page - 1) * perPage

	var conds []string
	var args []any
	if search != "" {
		like := "%" + search + "%"
		conds = append(conds, "(j.nama LIKE ? OR j.email LIKE ?)")
		args = append(args, like, like)
	}
	if status == "draft" || status == "pending" || status == "aktif" || status == "selesai" || status == "batal" {
		conds = append(conds, "pd.status = ?")
		args = append(args, status)
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM pendaftarans pd LEFT JOIN jamaahs j ON j.id = pd.jamaah_id `+where, args...).Scan(&total)

	qArgs := append(append([]any{}, args...), perPage, offset)
	rows, err := a.DB.Query(`SELECT pd.id, pd.jamaah_id, pd.paket_umrah_id, pd.tanggal_pendaftaran, pd.status, pd.catatan, pd.created_at, pd.updated_at
		FROM pendaftarans pd LEFT JOIN jamaahs j ON j.id = pd.jamaah_id `+where+` ORDER BY pd.tanggal_pendaftaran DESC, pd.id DESC LIMIT ? OFFSET ?`, qArgs...)
	var list []models.Pendaftaran
	if err == nil {
		for rows.Next() {
			var pd models.Pendaftaran
			var tgl, cat, c, u sql.NullString
			if err := rows.Scan(&pd.ID, &pd.JamaahID, &pd.PaketUmrahID, &tgl, &pd.Status, &cat, &c, &u); err == nil {
				pd.TanggalPendaftaran = parseTime(tgl)
				pd.Catatan = cat.String
				pd.CreatedAt = parseTime(c)
				pd.UpdatedAt = parseTime(u)
				list = append(list, pd)
			}
		}
		rows.Close()
	}
	for i := range list {
		if j, err := a.getJamaahByID(list[i].JamaahID); err == nil {
			list[i].Jamaah = j
		}
		if pkt, err := a.getPaketByID(list[i].PaketUmrahID, false); err == nil {
			list[i].PaketUmrah = pkt
		}
		list[i].PembayaranTerakhir = a.getLatestPembayaran(list[i].ID)
	}

	data := struct {
		ViewData
		Pendaftarans []models.Pendaftaran
		Search       string
		Status       string
		Pagination   models.Pagination
	}{
		ViewData:     a.baseView(w, r, "Daftar Pendaftaran"),
		Pendaftarans: list,
		Search:       search,
		Status:       status,
		Pagination:   buildPagination("/admin/pendaftaran", r.URL.Query(), page, perPage, total),
	}
	a.Renderer.Render(w, "admin/pendaftaran", data)
}

func (a *App) AdminPendaftaranStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	status := r.FormValue("status")
	if status != "draft" && status != "pending" && status != "aktif" && status != "selesai" && status != "batal" {
		a.redirectWithFlash(w, r, "/admin/pendaftaran", "error", "Status tidak valid.")
		return
	}
	_, _ = a.DB.Exec(`UPDATE pendaftarans SET status=?, updated_at=? WHERE id=?`, status, time.Now().Format("2006-01-02 15:04:05"), id)
	a.redirectWithFlash(w, r, "/admin/pendaftaran", "success", "Status pendaftaran berhasil diperbarui.")
}

func (a *App) queryPembayarans(search, status string, limit, offset int) ([]models.Pembayaran, int, error) {
	var conds []string
	var args []any
	if status == "menunggu" || status == "terverifikasi" || status == "ditolak" {
		conds = append(conds, "pb.status = ?")
		args = append(args, status)
	}
	if search != "" {
		like := "%" + search + "%"
		conds = append(conds, "(j.nama LIKE ? OR j.email LIKE ?)")
		args = append(args, like, like)
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	err := a.DB.QueryRow(`SELECT COUNT(*) FROM pembayarans pb
		LEFT JOIN pendaftarans pd ON pd.id = pb.pendaftaran_id
		LEFT JOIN jamaahs j ON j.id = pd.jamaah_id `+where, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	sqlStr := `SELECT pb.id FROM pembayarans pb
		LEFT JOIN pendaftarans pd ON pd.id = pb.pendaftaran_id
		LEFT JOIN jamaahs j ON j.id = pd.jamaah_id ` + where + ` ORDER BY pb.created_at DESC, pb.id DESC`
	qArgs := append([]any{}, args...)
	if limit > 0 {
		sqlStr += " LIMIT ? OFFSET ?"
		qArgs = append(qArgs, limit, offset)
	}

	rows, err := a.DB.Query(sqlStr, qArgs...)
	if err != nil {
		return nil, 0, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()

	var list []models.Pembayaran
	for _, id := range ids {
		if pb, err := a.getPembayaranWithRelations(id); err == nil {
			list = append(list, *pb)
		}
	}
	return list, total, nil
}

func (a *App) AdminPembayaranIndex(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	page := parsePage(r)
	perPage := 12
	offset := (page - 1) * perPage

	list, total, _ := a.queryPembayarans(search, status, perPage, offset)

	var totalVerified float64
	var totalPending int
	_ = a.DB.QueryRow(`SELECT COALESCE(SUM(total), 0) FROM pembayarans WHERE status = 'terverifikasi'`).Scan(&totalVerified)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM pembayarans WHERE status = 'menunggu'`).Scan(&totalPending)

	data := struct {
		ViewData
		Pembayarans   []models.Pembayaran
		TotalVerified float64
		TotalPending  int
		Search        string
		Status        string
		Pagination    models.Pagination
	}{
		ViewData:      a.baseView(w, r, "Kelola Pembayaran"),
		Pembayarans:   list,
		TotalVerified: totalVerified,
		TotalPending:  totalPending,
		Search:        search,
		Status:        status,
		Pagination:    buildPagination("/admin/pembayaran", r.URL.Query(), page, perPage, total),
	}
	a.Renderer.Render(w, "admin/pembayaran", data)
}

func (a *App) AdminPembayaranStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	status := r.FormValue("status")
	if status != "menunggu" && status != "terverifikasi" && status != "ditolak" {
		a.redirectWithFlash(w, r, "/admin/pembayaran", "error", "Status pembayaran tidak valid.")
		return
	}
	pb, err := a.getPembayaranWithRelations(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	nowStr := time.Now().Format("2006-01-02 15:04:05")
	_, _ = a.DB.Exec(`UPDATE pembayarans SET status=?, updated_at=? WHERE id=?`, status, nowStr, id)

	if status == "terverifikasi" && pb.Pendaftaran != nil {
		_, _ = a.DB.Exec(`UPDATE pendaftarans SET status='aktif', updated_at=? WHERE id=?`, nowStr, pb.Pendaftaran.ID)
		if pb.Pendaftaran.Jamaah != nil {
			_, _ = a.DB.Exec(`UPDATE jamaahs SET status_verifikasi='terverifikasi', updated_at=? WHERE id=?`, nowStr, pb.Pendaftaran.Jamaah.ID)
		}
	}

	a.redirectWithFlash(w, r, "/admin/pembayaran", "success", "Status pembayaran berhasil diperbarui.")
}

func (a *App) AdminPembayaranExport(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	list, _, err := a.queryPembayarans(search, status, 0, 0)
	if err != nil {
		http.Error(w, "Gagal mengambil data pembayaran", http.StatusInternalServerError)
		return
	}
	xlsxBytes, filename, err := export.PembayaranExcel(list)
	if err != nil {
		http.Error(w, "Gagal membuat file Excel", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	_, _ = w.Write(xlsxBytes)
}

func (a *App) AdminPembayaranInvoice(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	pb, err := a.getPembayaranWithRelations(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	pdfBytes, filename, err := invoice.GeneratePembayaranPDF(pb)
	if err != nil {
		http.Error(w, "Gagal membuat invoice PDF", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	_, _ = w.Write(pdfBytes)
}
