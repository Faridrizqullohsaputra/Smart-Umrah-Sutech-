package handlers

import (
	"net/http"

	"smart-umrah-go/internal/models"
)

func (a *App) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	pakets, err := a.getAktifPakets(3)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	data := struct {
		ViewData
		Pakets []models.PaketUmrah
	}{
		ViewData: a.baseView(w, r, "Smart Umrah — Wujudkan Perjalanan Ibadah"),
		Pakets:   pakets,
	}
	a.Renderer.Render(w, "welcome", data)
}
