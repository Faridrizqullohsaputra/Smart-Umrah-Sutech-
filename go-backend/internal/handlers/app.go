package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"smart-umrah-go/internal/config"
	"smart-umrah-go/internal/middleware"
	"smart-umrah-go/internal/models"
	"smart-umrah-go/internal/render"
	"smart-umrah-go/internal/session"
)

type App struct {
	DB       *sql.DB
	Sessions *session.Store
	Renderer *render.Engine
	Config   config.Config
}

type ViewData struct {
	Title       string
	User        *models.User
	CurrentPath string
	CSRFToken   string
	Success     string
	Error       string
	StatusMsg   string
	Errors      []string
	Old         map[string]string
}

func (a *App) baseView(w http.ResponseWriter, r *http.Request, title string) ViewData {
	sess := middleware.GetSession(r)
	vd := ViewData{
		Title:       title,
		User:        middleware.GetUser(r),
		CurrentPath: strings.TrimPrefix(r.URL.Path, "/"),
	}
	if sess != nil {
		vd.CSRFToken = sess.CSRFToken()
		vd.Success = sess.PopFlash("success")
		vd.Error = sess.PopFlash("error")
		vd.StatusMsg = sess.PopFlash("status")
		vd.Old = sess.PopOld()
		if errList := sess.PopFlash("errors"); errList != "" {
			_ = json.Unmarshal([]byte(errList), &vd.Errors)
		}
		_ = a.Sessions.Save(w, sess)
	}
	return vd
}

func (a *App) redirectWithFlash(w http.ResponseWriter, r *http.Request, target, key, msg string) {
	sess := middleware.GetSession(r)
	if sess != nil {
		sess.SetFlash(key, msg)
		_ = a.Sessions.Save(w, sess)
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (a *App) redirectWithErrors(w http.ResponseWriter, r *http.Request, target string, errs []string, old map[string]string) {
	sess := middleware.GetSession(r)
	if sess != nil {
		b, _ := json.Marshal(errs)
		sess.SetFlash("errors", string(b))
		if old != nil {
			sess.SetOld(old)
		}
		_ = a.Sessions.Save(w, sess)
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func parseTime(s sql.NullString) time.Time {
	if !s.Valid || s.String == "" {
		return time.Time{}
	}
	layouts := []string{
		"2006-01-02 15:04:05",
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s.String); err == nil {
			return t
		}
	}
	return time.Time{}
}

func parseNullTime(s sql.NullString) *time.Time {
	t := parseTime(s)
	if t.IsZero() {
		return nil
	}
	return &t
}

func parseInt64Param(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}

func parsePage(r *http.Request) int {
	p, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || p < 1 {
		return 1
	}
	return p
}

func buildPagination(basePath string, query url.Values, page, perPage, total int) models.Pagination {
	totalPages := int(math.Ceil(float64(total) / float64(perPage)))
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	makeURL := func(p int) string {
		q := url.Values{}
		for k, vs := range query {
			if k == "page" {
				continue
			}
			for _, v := range vs {
				q.Add(k, v)
			}
		}
		q.Set("page", strconv.Itoa(p))
		return basePath + "?" + q.Encode()
	}

	pg := models.Pagination{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
		HasPrev:    page > 1,
		HasNext:    page < totalPages,
	}
	if pg.HasPrev {
		pg.PrevURL = makeURL(page - 1)
	}
	if pg.HasNext {
		pg.NextURL = makeURL(page + 1)
	}
	for i := 1; i <= totalPages; i++ {
		pg.Links = append(pg.Links, models.PageLink{
			Label:   strconv.Itoa(i),
			URL:     makeURL(i),
			Active:  i == page,
			Enabled: true,
		})
	}
	return pg
}

func (a *App) scanPaket(scanner interface{ Scan(dest ...any) error }) (*models.PaketUmrah, error) {
	var p models.PaketUmrah
	var deskripsi, hotel, maskapai, tglBerangkat, lokasi, fasRaw, itiRaw, img sql.NullString
	var createdAt, updatedAt sql.NullString

	err := scanner.Scan(
		&p.ID, &p.Nama, &p.Tipe, &deskripsi, &p.Harga, &p.Durasi,
		&hotel, &maskapai, &tglBerangkat, &lokasi, &fasRaw, &itiRaw, &img,
		&p.Status, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.Deskripsi = deskripsi.String
	p.Hotel = hotel.String
	p.Maskapai = maskapai.String
	p.TanggalBerangkat = tglBerangkat.String
	p.LokasiKeberangkatan = lokasi.String
	p.Image = img.String
	p.CreatedAt = parseTime(createdAt)
	p.UpdatedAt = parseTime(updatedAt)

	if fasRaw.Valid && fasRaw.String != "" {
		_ = json.Unmarshal([]byte(fasRaw.String), &p.Fasilitas)
	}
	if itiRaw.Valid && itiRaw.String != "" {
		_ = json.Unmarshal([]byte(itiRaw.String), &p.Itinerary)
	}
	return &p, nil
}

func (a *App) getAktifPakets(limit int) ([]models.PaketUmrah, error) {
	q := `SELECT id, nama, tipe, deskripsi, harga, durasi, hotel, maskapai, tanggal_berangkat, lokasi_keberangkatan, fasilitas, itinerary, image, status, created_at, updated_at
		FROM paket_umrahs WHERE status = 'aktif' ORDER BY harga ASC`
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := a.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.PaketUmrah
	for rows.Next() {
		p, err := a.scanPaket(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *p)
	}
	return list, rows.Err()
}

func (a *App) getPaketByID(id int64, onlyAktif bool) (*models.PaketUmrah, error) {
	q := `SELECT id, nama, tipe, deskripsi, harga, durasi, hotel, maskapai, tanggal_berangkat, lokasi_keberangkatan, fasilitas, itinerary, image, status, created_at, updated_at
		FROM paket_umrahs WHERE id = ?`
	if onlyAktif {
		q += " AND status = 'aktif'"
	}
	row := a.DB.QueryRow(q, id)
	return a.scanPaket(row)
}

func (a *App) scanJamaah(scanner interface{ Scan(dest ...any) error }) (*models.Jamaah, error) {
	var j models.Jamaah
	var userID sql.NullInt64
	var email, telepon, nik, tempatLahir, tglLahir, jk, pasport, tglPaspor, alamat, fotoKTP, fotoPaspor, foto, createdAt, updatedAt sql.NullString

	err := scanner.Scan(
		&j.ID, &userID, &j.Nama, &email, &telepon, &nik, &tempatLahir, &tglLahir, &jk,
		&pasport, &tglPaspor, &alamat, &fotoKTP, &fotoPaspor, &foto, &j.StatusVerifikasi,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	if userID.Valid {
		uid := userID.Int64
		j.UserID = &uid
	}
	j.Email = email.String
	j.Telepon = telepon.String
	j.NIK = nik.String
	j.TempatLahir = tempatLahir.String
	j.TanggalLahir = parseNullTime(tglLahir)
	j.JenisKelamin = jk.String
	j.Pasport = pasport.String
	j.TanggalPaspor = parseNullTime(tglPaspor)
	j.Alamat = alamat.String
	j.FotoKTP = fotoKTP.String
	j.FotoPaspor = fotoPaspor.String
	j.Foto = foto.String
	j.CreatedAt = parseTime(createdAt)
	j.UpdatedAt = parseTime(updatedAt)
	return &j, nil
}

func (a *App) getJamaahByUserID(userID int64) (*models.Jamaah, error) {
	row := a.DB.QueryRow(`SELECT id, user_id, nama, email, telepon, nik, tempat_lahir, tanggal_lahir, jenis_kelamin, pasport, tanggal_paspor, alamat, foto_ktp, foto_paspor, foto, status_verifikasi, created_at, updated_at
		FROM jamaahs WHERE user_id = ? LIMIT 1`, userID)
	j, err := a.scanJamaah(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return j, err
}

func (a *App) getJamaahByID(id int64) (*models.Jamaah, error) {
	row := a.DB.QueryRow(`SELECT id, user_id, nama, email, telepon, nik, tempat_lahir, tanggal_lahir, jenis_kelamin, pasport, tanggal_paspor, alamat, foto_ktp, foto_paspor, foto, status_verifikasi, created_at, updated_at
		FROM jamaahs WHERE id = ?`, id)
	return a.scanJamaah(row)
}

func (a *App) getLatestPembayaran(pendaftaranID int64) *models.Pembayaran {
	var p models.Pembayaran
	var bukti, tglBayar, createdAt, updatedAt sql.NullString
	err := a.DB.QueryRow(`SELECT id, pendaftaran_id, metode, jumlah, biaya_admin, total, bukti_pembayaran, tanggal_bayar, status, created_at, updated_at
		FROM pembayarans WHERE pendaftaran_id = ? ORDER BY id DESC LIMIT 1`, pendaftaranID).
		Scan(&p.ID, &p.PendaftaranID, &p.Metode, &p.Jumlah, &p.BiayaAdmin, &p.Total, &bukti, &tglBayar, &p.Status, &createdAt, &updatedAt)
	if err != nil {
		return nil
	}
	p.BuktiPembayaran = bukti.String
	p.TanggalBayar = parseNullTime(tglBayar)
	p.CreatedAt = parseTime(createdAt)
	p.UpdatedAt = parseTime(updatedAt)
	return &p
}

func (a *App) getLatestPendaftaranForJamaah(jamaahID int64, paketID int64) *models.Pendaftaran {
	var pd models.Pendaftaran
	var tgl, catatan, createdAt, updatedAt sql.NullString
	var err error
	if paketID > 0 {
		err = a.DB.QueryRow(`SELECT id, jamaah_id, paket_umrah_id, tanggal_pendaftaran, status, catatan, created_at, updated_at
			FROM pendaftarans WHERE jamaah_id = ? AND paket_umrah_id = ? ORDER BY id DESC LIMIT 1`, jamaahID, paketID).
			Scan(&pd.ID, &pd.JamaahID, &pd.PaketUmrahID, &tgl, &pd.Status, &catatan, &createdAt, &updatedAt)
	} else {
		err = a.DB.QueryRow(`SELECT id, jamaah_id, paket_umrah_id, tanggal_pendaftaran, status, catatan, created_at, updated_at
			FROM pendaftarans WHERE jamaah_id = ? ORDER BY id DESC LIMIT 1`, jamaahID).
			Scan(&pd.ID, &pd.JamaahID, &pd.PaketUmrahID, &tgl, &pd.Status, &catatan, &createdAt, &updatedAt)
	}
	if err != nil {
		return nil
	}
	pd.TanggalPendaftaran = parseTime(tgl)
	pd.Catatan = catatan.String
	pd.CreatedAt = parseTime(createdAt)
	pd.UpdatedAt = parseTime(updatedAt)
	if pkt, err := a.getPaketByID(pd.PaketUmrahID, false); err == nil {
		pd.PaketUmrah = pkt
	}
	pd.PembayaranTerakhir = a.getLatestPembayaran(pd.ID)
	return &pd
}

func (a *App) getPembayaranWithRelations(id int64) (*models.Pembayaran, error) {
	var p models.Pembayaran
	var bukti, tglBayar, createdAt, updatedAt sql.NullString
	err := a.DB.QueryRow(`SELECT id, pendaftaran_id, metode, jumlah, biaya_admin, total, bukti_pembayaran, tanggal_bayar, status, created_at, updated_at
		FROM pembayarans WHERE id = ?`, id).
		Scan(&p.ID, &p.PendaftaranID, &p.Metode, &p.Jumlah, &p.BiayaAdmin, &p.Total, &bukti, &tglBayar, &p.Status, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	p.BuktiPembayaran = bukti.String
	p.TanggalBayar = parseNullTime(tglBayar)
	p.CreatedAt = parseTime(createdAt)
	p.UpdatedAt = parseTime(updatedAt)

	var pd models.Pendaftaran
	var pdTgl, pdCat, pdC, pdU sql.NullString
	err = a.DB.QueryRow(`SELECT id, jamaah_id, paket_umrah_id, tanggal_pendaftaran, status, catatan, created_at, updated_at
		FROM pendaftarans WHERE id = ?`, p.PendaftaranID).
		Scan(&pd.ID, &pd.JamaahID, &pd.PaketUmrahID, &pdTgl, &pd.Status, &pdCat, &pdC, &pdU)
	if err == nil {
		pd.TanggalPendaftaran = parseTime(pdTgl)
		pd.Catatan = pdCat.String
		pd.CreatedAt = parseTime(pdC)
		pd.UpdatedAt = parseTime(pdU)
		if j, err := a.getJamaahByID(pd.JamaahID); err == nil {
			pd.Jamaah = j
		}
		if pkt, err := a.getPaketByID(pd.PaketUmrahID, false); err == nil {
			pd.PaketUmrah = pkt
		}
		p.Pendaftaran = &pd
	}
	return &p, nil
}
