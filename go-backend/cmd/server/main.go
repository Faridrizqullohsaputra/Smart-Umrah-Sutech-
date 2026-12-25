package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"smart-umrah-go/internal/config"
	"smart-umrah-go/internal/db"
	"smart-umrah-go/internal/handlers"
	"smart-umrah-go/internal/middleware"
	"smart-umrah-go/internal/render"
	"smart-umrah-go/internal/session"
)

func main() {
	cfg := config.Load()

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer conn.Close()

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatalf("create upload dir failed: %v", err)
	}

	renderer, err := render.New("templates")
	if err != nil {
		log.Fatalf("template parse failed: %v", err)
	}

	sessions := session.NewStore(conn)
	mw := &middleware.Manager{
		DB:       conn,
		Sessions: sessions,
	}
	app := &handlers.App{
		DB:       conn,
		Sessions: sessions,
		Renderer: renderer,
		Config:   cfg,
	}

	mux := http.NewServeMux()

	// Static uploads at /storage/ with path traversal protection
	absUploadDir, err := filepath.Abs(cfg.UploadDir)
	if err != nil {
		log.Fatalf("abs upload dir: %v", err)
	}
	fileServer := http.FileServer(http.Dir(absUploadDir))
	mux.HandleFunc("GET /storage/{path...}", func(w http.ResponseWriter, r *http.Request) {
		rel := r.PathValue("path")
		if rel == "" || strings.Contains(rel, "..") {
			http.NotFound(w, r)
			return
		}
		http.StripPrefix("/storage/", fileServer).ServeHTTP(w, r)
	})

	// Public route
	mux.HandleFunc("GET /", app.Home)

	// Auth routes (guest only)
	mux.HandleFunc("GET /login", mw.RequireGuest(app.ShowLogin))
	mux.HandleFunc("POST /login", mw.RequireGuest(app.Login))
	mux.HandleFunc("GET /register", mw.RequireGuest(app.ShowRegister))
	mux.HandleFunc("POST /register", mw.RequireGuest(app.Register))
	mux.HandleFunc("GET /forgot-password", mw.RequireGuest(app.ShowForgotPassword))
	mux.HandleFunc("POST /forgot-password", mw.RequireGuest(app.SendResetOTP))
	mux.HandleFunc("GET /verify-otp", mw.RequireGuest(app.ShowVerifyOTP))
	mux.HandleFunc("POST /verify-otp", mw.RequireGuest(app.VerifyOTP))
	mux.HandleFunc("GET /new-password", mw.RequireGuest(app.ShowNewPassword))
	mux.HandleFunc("POST /update-password", mw.RequireGuest(app.UpdatePassword))

	// Logout (auth only)
	mux.HandleFunc("POST /logout", mw.RequireAuth(app.Logout))

	// Jamaah routes (auth + jamaah role)
	mux.HandleFunc("GET /dashboard", mw.RequireJamaah(app.JamaahDashboard))
	mux.HandleFunc("GET /paket/{id}", mw.RequireJamaah(app.JamaahPaketDetail))
	mux.HandleFunc("GET /pendaftaran/{id}", mw.RequireJamaah(app.ShowPendaftaran))
	mux.HandleFunc("POST /pendaftaran/{id}/draft", mw.RequireJamaah(app.SaveDraftPendaftaran))
	mux.HandleFunc("POST /pendaftaran/{id}/submit", mw.RequireJamaah(app.SubmitPendaftaran))
	mux.HandleFunc("GET /pembayaran/{id}", mw.RequireJamaah(app.ShowPembayaran))
	mux.HandleFunc("POST /pembayaran/{id}/confirm", mw.RequireJamaah(app.ConfirmPembayaran))
	mux.HandleFunc("GET /pembayaran/{id}/status/{pembayaran}", mw.RequireJamaah(app.StatusPembayaran))
	mux.HandleFunc("GET /pembayaran/{id}/invoice/{pembayaran}", mw.RequireJamaah(app.JamaahInvoice))

	// Admin routes (auth + admin role)
	mux.HandleFunc("GET /admin/dashboard", mw.RequireAdmin(app.AdminDashboard))
	mux.HandleFunc("GET /admin/dashboard/search", mw.RequireAdmin(app.AdminDashboardSearch))
	mux.HandleFunc("GET /admin/jamaah", mw.RequireAdmin(app.AdminJamaahIndex))
	mux.HandleFunc("GET /admin/jamaah/{id}", mw.RequireAdmin(app.AdminJamaahDetail))
	mux.HandleFunc("PUT /admin/jamaah/{id}", mw.RequireAdmin(app.AdminJamaahUpdate))
	mux.HandleFunc("POST /admin/jamaah/{id}/verify", mw.RequireAdmin(app.AdminJamaahVerify))
	mux.HandleFunc("DELETE /admin/jamaah/{id}", mw.RequireAdmin(app.AdminJamaahDestroy))
	mux.HandleFunc("GET /admin/belum-verifikasi", mw.RequireAdmin(app.AdminBelumVerifikasi))
	mux.HandleFunc("GET /admin/paket", mw.RequireAdmin(app.AdminPaketIndex))
	mux.HandleFunc("POST /admin/paket", mw.RequireAdmin(app.AdminPaketStore))
	mux.HandleFunc("PUT /admin/paket/{id}", mw.RequireAdmin(app.AdminPaketUpdate))
	mux.HandleFunc("DELETE /admin/paket/{id}", mw.RequireAdmin(app.AdminPaketDestroy))
	mux.HandleFunc("GET /admin/pendaftaran", mw.RequireAdmin(app.AdminPendaftaranIndex))
	mux.HandleFunc("POST /admin/pendaftaran/{id}/status", mw.RequireAdmin(app.AdminPendaftaranStatus))
	mux.HandleFunc("GET /admin/pembayaran", mw.RequireAdmin(app.AdminPembayaranIndex))
	mux.HandleFunc("POST /admin/pembayaran/{id}/status", mw.RequireAdmin(app.AdminPembayaranStatus))
	mux.HandleFunc("GET /admin/pembayaran/export", mw.RequireAdmin(app.AdminPembayaranExport))
	mux.HandleFunc("GET /admin/pembayaran/{id}/invoice", mw.RequireAdmin(app.AdminPembayaranInvoice))

	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:         addr,
		Handler:      mw.Wrap(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Smart Umrah (Golang) berjalan di http://localhost%s", addr)
	log.Printf("Akun demo Admin : admin@smartumrah.test / password")
	log.Printf("Akun demo Jamaah: siti.aminah@email.com / password")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
