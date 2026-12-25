package render

import (
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type Engine struct {
	templates map[string]*template.Template
}

var indoMonthsShort = map[time.Month]string{
	time.January: "Jan", time.February: "Feb", time.March: "Mar", time.April: "Apr",
	time.May: "Mei", time.June: "Jun", time.July: "Jul", time.August: "Agu",
	time.September: "Sep", time.October: "Okt", time.November: "Nov", time.December: "Des",
}

var indoMonthsLong = map[time.Month]string{
	time.January: "Januari", time.February: "Februari", time.March: "Maret", time.April: "April",
	time.May: "Mei", time.June: "Juni", time.July: "Juli", time.August: "Agustus",
	time.September: "September", time.October: "Oktober", time.November: "November", time.December: "Desember",
}

func FuncMap() template.FuncMap {
	return template.FuncMap{
		"formatRp": func(v float64) string {
			return FormatNumber(v)
		},
		"formatInt": func(v int) string {
			return FormatNumber(float64(v))
		},
		"formatJt": func(v float64) string {
			jt := v / 1000000.0
			s := fmt.Sprintf("%.1f", jt)
			return strings.ReplaceAll(s, ".", ",")
		},
		"formatDate": func(t time.Time) string {
			if t.IsZero() {
				return "-"
			}
			return fmt.Sprintf("%02d %s %d", t.Day(), indoMonthsShort[t.Month()], t.Year())
		},
		"formatDateLong": func(t time.Time) string {
			if t.IsZero() {
				return "-"
			}
			return fmt.Sprintf("%02d %s %d", t.Day(), indoMonthsLong[t.Month()], t.Year())
		},
		"formatDateTime": func(t time.Time) string {
			if t.IsZero() {
				return "-"
			}
			return fmt.Sprintf("%02d %s %d %02d:%02d", t.Day(), indoMonthsLong[t.Month()], t.Year(), t.Hour(), t.Minute())
		},
		"limit": func(s string, max int) string {
			runes := []rune(s)
			if len(runes) <= max {
				return s
			}
			return string(runes[:max]) + "..."
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"add": func(a, b int) int {
			return a + b
		},
		"hasPrefix": func(s, prefix string) bool {
			return strings.HasPrefix(s, prefix)
		},
		"upperFirst": func(s string) string {
			if s == "" {
				return ""
			}
			return strings.ToUpper(s[:1]) + s[1:]
		},
		"year": func() int {
			return time.Now().Year()
		},
		"bgPaket": func(tipe, image string) template.CSS {
			if image != "" {
				safe := strings.ReplaceAll(image, "'", "")
				safe = strings.ReplaceAll(safe, "\"", "")
				return template.CSS(fmt.Sprintf(`background-image: linear-gradient(to top, rgba(0,0,0,0.7), rgba(0,0,0,0.3)), url("/storage/%s"); background-size: cover; background-position: center;`, safe))
			}
			switch tipe {
			case "vip":
				return template.CSS("background: linear-gradient(135deg, #9370db, #8b5fbf);")
			case "plus":
				return template.CSS("background: linear-gradient(135deg, #d4a137, #b8860b);")
			default:
				return template.CSS("background: linear-gradient(135deg, #0c8a63, #087554);")
			}
		},
		"heroPaketStyle": func(image string) template.HTMLAttr {
			if image == "" {
				return ""
			}
			safe := strings.ReplaceAll(image, "'", "")
			safe = strings.ReplaceAll(safe, "\"", "")
			return template.HTMLAttr(fmt.Sprintf(`style="background-image: linear-gradient(to top, rgba(0,0,0,0.65), rgba(0,0,0,0.25)), url('/storage/%s'); background-size: cover; background-position: center;"`, safe))
		},
		"old": func(m map[string]string, key, fallback string) string {
			if m != nil {
				if v, ok := m[key]; ok {
					return v
				}
			}
			return fallback
		},
		"oldOr": func(m map[string]string, draft map[string]string, key, fallback string) string {
			if m != nil {
				if v, ok := m[key]; ok && v != "" {
					return v
				}
			}
			if draft != nil {
				if v, ok := draft[key]; ok && v != "" {
					return v
				}
			}
			return fallback
		},
		"hargaRaw": func(v float64) string {
			return fmt.Sprintf("%.0f", math.Round(v))
		},
	}
}

func FormatNumber(v float64) string {
	n := int64(math.Round(v))
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var out []byte
	rem := len(s) % 3
	if rem > 0 {
		out = append(out, s[:rem]...)
		if len(s) > rem {
			out = append(out, '.')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out = append(out, '.')
		}
		out = append(out, s[i:i+3]...)
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}

func New(dir string) (*Engine, error) {
	funcs := FuncMap()
	tmpls := map[string]*template.Template{}

	standalone := []struct {
		name  string
		files []string
	}{
		{"welcome", []string{"welcome.html", "partials/navbar.html"}},
		{"auth/login", []string{"auth/login.html"}},
		{"auth/register", []string{"auth/register.html"}},
		{"auth/forgot-password", []string{"auth/forgot-password.html"}},
		{"auth/verify-otp", []string{"auth/verify-otp.html"}},
		{"auth/new-password", []string{"auth/new-password.html"}},
	}

	for _, item := range standalone {
		paths := make([]string, len(item.files))
		for i, f := range item.files {
			paths[i] = filepath.Join(dir, f)
		}
		t, err := template.New(filepath.Base(paths[0])).Funcs(funcs).ParseFiles(paths...)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", item.name, err)
		}
		tmpls[item.name] = t
	}

	jamaahPages := []string{
		"jamaah/dashboard",
		"jamaah/paket-detail",
		"jamaah/pendaftaran",
		"jamaah/pembayaran",
		"jamaah/status-pembayaran",
	}
	for _, p := range jamaahPages {
		t, err := template.New("layout").Funcs(funcs).ParseFiles(
			filepath.Join(dir, "layouts/jamaah.html"),
			filepath.Join(dir, p+".html"),
		)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", p, err)
		}
		tmpls[p] = t
	}

	adminPages := []string{
		"admin/dashboard",
		"admin/jamaah",
		"admin/jamaah-detail",
		"admin/belum-verifikasi",
		"admin/paket",
		"admin/pendaftaran",
		"admin/pembayaran",
	}
	for _, p := range adminPages {
		t, err := template.New("layout").Funcs(funcs).ParseFiles(
			filepath.Join(dir, "layouts/admin.html"),
			filepath.Join(dir, p+".html"),
		)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", p, err)
		}
		tmpls[p] = t
	}

	return &Engine{templates: tmpls}, nil
}

func (e *Engine) Render(w http.ResponseWriter, name string, data any) {
	t, ok := e.templates[name]
	if !ok {
		http.Error(w, "Template not found: "+name, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	var execName string
	if strings.HasPrefix(name, "jamaah/") || strings.HasPrefix(name, "admin/") {
		execName = "layout"
	} else {
		execName = filepath.Base(name) + ".html"
	}
	if err := t.ExecuteTemplate(w, execName, data); err != nil {
		log.Printf("template render error (%s): %v", name, err)
		http.Error(w, "Template render error", http.StatusInternalServerError)
	}
}
