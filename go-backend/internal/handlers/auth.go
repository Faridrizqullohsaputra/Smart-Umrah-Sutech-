package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"fmt"
	"math/big"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"smart-umrah-go/internal/middleware"
)

func (a *App) ShowLogin(w http.ResponseWriter, r *http.Request) {
	vd := a.baseView(w, r, "Login - Smart Umrah")
	a.Renderer.Render(w, "auth/login", vd)
}

func (a *App) Login(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	password := r.FormValue("password")
	remember := r.FormValue("remember") != ""

	old := map[string]string{"email": email}
	if remember {
		old["remember"] = "1"
	}

	if email == "" || password == "" {
		sess := middleware.GetSession(r)
		sess.SetOld(old)
		sess.SetFlash("error", "Email dan kata sandi wajib diisi.")
		_ = a.Sessions.Save(w, sess)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	var id int64
	var name, hash, role string
	err := a.DB.QueryRow(`SELECT id, name, password, role FROM users WHERE LOWER(email) = ?`, email).
		Scan(&id, &name, &hash, &role)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		sess := middleware.GetSession(r)
		sess.SetOld(old)
		sess.SetFlash("error", "Email atau kata sandi salah.")
		_ = a.Sessions.Save(w, sess)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	sess := middleware.GetSession(r)
	intended := sess.GetString("intended_url")
	sess.Delete("intended_url")
	sess.UserID = id
	if role == "admin" {
		sess.SetFlash("success", "Selamat datang, Admin!")
	} else {
		sess.SetFlash("success", "Selamat datang kembali, "+name+"!")
	}
	_ = a.Sessions.Regenerate(w, sess, remember)

	if intended != "" && strings.HasPrefix(intended, "/") && !strings.HasPrefix(intended, "//") {
		if role == "admin" && strings.HasPrefix(intended, "/admin") {
			http.Redirect(w, r, intended, http.StatusSeeOther)
			return
		}
		if role != "admin" && !strings.HasPrefix(intended, "/admin") {
			http.Redirect(w, r, intended, http.StatusSeeOther)
			return
		}
	}

	if role == "admin" {
		http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (a *App) Logout(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	if sess != nil {
		_ = a.Sessions.Destroy(w, sess)
	}
	newSess := a.Sessions.Load(&http.Request{})
	newSess.SetFlash("success", "Anda telah berhasil keluar.")
	_ = a.Sessions.Save(w, newSess)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *App) ShowRegister(w http.ResponseWriter, r *http.Request) {
	vd := a.baseView(w, r, "Daftar - Smart Umrah")
	a.Renderer.Render(w, "auth/register", vd)
}

func (a *App) Register(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	phone := strings.TrimSpace(r.FormValue("phone"))
	password := r.FormValue("password")
	confirm := r.FormValue("password_confirmation")

	old := map[string]string{"name": name, "email": email, "phone": phone}
	var errs []string

	if name == "" {
		errs = append(errs, "Nama lengkap wajib diisi.")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		errs = append(errs, "Format email tidak valid.")
	}
	if phone == "" || len(phone) > 20 {
		errs = append(errs, "Nomor handphone wajib diisi (maks. 20 karakter).")
	}
	if len(password) < 8 {
		errs = append(errs, "Kata sandi minimal 8 karakter.")
	}
	if password != confirm {
		errs = append(errs, "Konfirmasi kata sandi tidak cocok.")
	}

	if len(errs) == 0 {
		var exists int
		_ = a.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE LOWER(email) = ?`, email).Scan(&exists)
		if exists > 0 {
			errs = append(errs, "Email sudah terdaftar.")
		}
	}

	if len(errs) > 0 {
		a.redirectWithErrors(w, r, "/register", errs, old)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		a.redirectWithErrors(w, r, "/register", []string{"Gagal memproses kata sandi."}, old)
		return
	}

	nowStr := time.Now().Format("2006-01-02 15:04:05")
	tx, err := a.DB.Begin()
	if err != nil {
		a.redirectWithErrors(w, r, "/register", []string{"Terjadi kesalahan database."}, old)
		return
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO users (name, email, password, phone, role, created_at, updated_at) VALUES (?, ?, ?, ?, 'jamaah', ?, ?)`,
		name, email, string(hash), phone, nowStr, nowStr)
	if err != nil {
		a.redirectWithErrors(w, r, "/register", []string{"Gagal membuat akun baru."}, old)
		return
	}
	userID, _ := res.LastInsertId()

	_, err = tx.Exec(`INSERT INTO jamaahs (user_id, nama, email, telepon, status_verifikasi, created_at, updated_at) VALUES (?, ?, ?, ?, 'belum', ?, ?)`,
		userID, name, email, phone, nowStr, nowStr)
	if err != nil {
		a.redirectWithErrors(w, r, "/register", []string{"Gagal menyimpan data jamaah."}, old)
		return
	}
	if err := tx.Commit(); err != nil {
		a.redirectWithErrors(w, r, "/register", []string{"Gagal menyimpan registrasi."}, old)
		return
	}

	a.redirectWithFlash(w, r, "/login", "success", "Registrasi berhasil. Silakan login dengan akun Anda.")
}

func (a *App) ShowForgotPassword(w http.ResponseWriter, r *http.Request) {
	vd := a.baseView(w, r, "Lupa Password - Smart Umrah")
	a.Renderer.Render(w, "auth/forgot-password", vd)
}

func (a *App) SendResetOTP(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	if _, err := mail.ParseAddress(email); err != nil {
		a.redirectWithFlash(w, r, "/forgot-password", "error", "Format email tidak valid.")
		return
	}

	var id int64
	err := a.DB.QueryRow(`SELECT id FROM users WHERE LOWER(email) = ?`, email).Scan(&id)
	if err == sql.ErrNoRows {
		sess := middleware.GetSession(r)
		sess.SetOld(map[string]string{"email": email})
		sess.SetFlash("error", "Email tidak ditemukan dalam sistem kami.")
		_ = a.Sessions.Save(w, sess)
		http.Redirect(w, r, "/forgot-password", http.StatusSeeOther)
		return
	}

	n, _ := rand.Int(rand.Reader, big.NewInt(9000))
	otp := fmt.Sprintf("%04d", n.Int64()+1000)

	sess := middleware.GetSession(r)
	sess.Set("otp", otp)
	sess.Set("otp_email", email)
	sess.Set("otp_expires_at", float64(time.Now().Add(10*time.Minute).Unix()))
	sess.Delete("otp_verified")
	sess.SetFlash("success", "Kode OTP telah dikirim. Untuk keperluan demo, kode OTP Anda adalah: "+otp)
	_ = a.Sessions.Save(w, sess)

	http.Redirect(w, r, "/verify-otp", http.StatusSeeOther)
}

func (a *App) ShowVerifyOTP(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	if sess.GetString("otp") == "" {
		http.Redirect(w, r, "/forgot-password", http.StatusSeeOther)
		return
	}
	vd := a.baseView(w, r, "Verifikasi OTP - Smart Umrah")
	a.Renderer.Render(w, "auth/verify-otp", vd)
}

func (a *App) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	otp1 := strings.TrimSpace(r.FormValue("otp1"))
	otp2 := strings.TrimSpace(r.FormValue("otp2"))
	otp3 := strings.TrimSpace(r.FormValue("otp3"))
	otp4 := strings.TrimSpace(r.FormValue("otp4"))

	if len(otp1) != 1 || len(otp2) != 1 || len(otp3) != 1 || len(otp4) != 1 {
		a.redirectWithFlash(w, r, "/verify-otp", "error", "Masukkan 4 digit kode OTP dengan lengkap.")
		return
	}

	sess := middleware.GetSession(r)
	otpSession := sess.GetString("otp")
	exp := sess.GetInt64("otp_expires_at")
	if otpSession == "" || exp == 0 || time.Now().Unix() > exp {
		a.redirectWithFlash(w, r, "/verify-otp", "error", "Kode OTP telah kedaluwarsa. Silakan minta kode baru.")
		return
	}

	otpInput := otp1 + otp2 + otp3 + otp4
	if subtle.ConstantTimeCompare([]byte(otpSession), []byte(otpInput)) == 1 {
		sess.Set("otp_verified", true)
		_ = a.Sessions.Save(w, sess)
		http.Redirect(w, r, "/new-password", http.StatusSeeOther)
		return
	}

	a.redirectWithFlash(w, r, "/verify-otp", "error", "Kode OTP salah. Silakan coba lagi.")
}

func (a *App) ShowNewPassword(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	if !sess.GetBool("otp_verified") {
		http.Redirect(w, r, "/forgot-password", http.StatusSeeOther)
		return
	}
	vd := a.baseView(w, r, "Password Baru - Smart Umrah")
	a.Renderer.Render(w, "auth/new-password", vd)
}

func (a *App) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	otpEmail := sess.GetString("otp_email")
	if !sess.GetBool("otp_verified") || otpEmail == "" {
		a.redirectWithFlash(w, r, "/forgot-password", "error", "Sesi tidak valid. Silakan ulangi proses reset password.")
		return
	}

	password := r.FormValue("password")
	confirm := r.FormValue("password_confirmation")
	if len(password) < 8 {
		a.redirectWithErrors(w, r, "/new-password", []string{"Password baru minimal 8 karakter."}, nil)
		return
	}
	if password != confirm {
		a.redirectWithErrors(w, r, "/new-password", []string{"Konfirmasi password tidak cocok."}, nil)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		a.redirectWithErrors(w, r, "/new-password", []string{"Gagal memproses password baru."}, nil)
		return
	}

	res, err := a.DB.Exec(`UPDATE users SET password = ?, updated_at = ? WHERE LOWER(email) = ?`,
		string(hash), time.Now().Format("2006-01-02 15:04:05"), otpEmail)
	if err != nil {
		a.redirectWithFlash(w, r, "/forgot-password", "error", "User tidak ditemukan.")
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		a.redirectWithFlash(w, r, "/forgot-password", "error", "User tidak ditemukan.")
		return
	}

	sess.Delete("otp")
	sess.Delete("otp_email")
	sess.Delete("otp_expires_at")
	sess.Delete("otp_verified")
	sess.SetFlash("success", "Password berhasil diperbarui. Silakan login.")
	_ = a.Sessions.Save(w, sess)

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
