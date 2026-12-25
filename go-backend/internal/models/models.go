package models

import (
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"
)

type User struct {
	ID        int64
	Name      string
	Email     string
	Password  string
	Phone     string
	Role      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (u *User) IsAdmin() bool {
	return u != nil && u.Role == "admin"
}

func (u *User) Initial() string {
	if u == nil {
		return "U"
	}
	name := strings.TrimSpace(u.Name)
	if name == "" {
		return "U"
	}
	r, _ := utf8.DecodeRuneInString(name)
	return strings.ToUpper(string(r))
}

type ItineraryItem struct {
	Day   string `json:"day"`
	Title string `json:"title"`
	Desc  string `json:"desc"`
}

type PaketUmrah struct {
	ID                  int64
	Nama                string
	Tipe                string
	Deskripsi           string
	Harga               float64
	Durasi              int
	Hotel               string
	Maskapai            string
	TanggalBerangkat    string
	LokasiKeberangkatan string
	Fasilitas           []string
	Itinerary           []ItineraryItem
	Image               string
	Status              string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (p *PaketUmrah) DurasiText() string {
	malam := p.Durasi - 1
	if malam < 0 {
		malam = 0
	}
	return formatInt(p.Durasi) + " hari / " + formatInt(malam) + " malam"
}

func (p *PaketUmrah) TipeLabel() string {
	switch p.Tipe {
	case "vip":
		return "VIP"
	case "plus":
		return "Plus"
	default:
		return "Reguler"
	}
}

func (p *PaketUmrah) FasilitasText() string {
	return strings.Join(p.Fasilitas, "\n")
}

func (p *PaketUmrah) FasilitasJSON() string {
	if len(p.Fasilitas) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(p.Fasilitas)
	return string(b)
}

func (p *PaketUmrah) ItineraryJSON() string {
	if len(p.Itinerary) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(p.Itinerary)
	return string(b)
}

func (p *PaketUmrah) FasilitasTop5() []string {
	if len(p.Fasilitas) > 5 {
		return p.Fasilitas[:5]
	}
	return p.Fasilitas
}

type Jamaah struct {
	ID               int64
	UserID           *int64
	Nama             string
	Email            string
	Telepon          string
	NIK              string
	TempatLahir      string
	TanggalLahir     *time.Time
	JenisKelamin     string
	Pasport          string
	TanggalPaspor    *time.Time
	Alamat           string
	FotoKTP          string
	FotoPaspor       string
	Foto             string
	StatusVerifikasi string
	CreatedAt        time.Time
	UpdatedAt        time.Time

	LastPendaftaran *Pendaftaran
}

func (j *Jamaah) Inisial() string {
	name := strings.TrimSpace(j.Nama)
	if name == "" {
		return "?"
	}
	r, _ := utf8.DecodeRuneInString(name)
	return strings.ToUpper(string(r))
}

func (j *Jamaah) TanggalLahirInput() string {
	if j.TanggalLahir == nil {
		return ""
	}
	return j.TanggalLahir.Format("2006-01-02")
}

type Pendaftaran struct {
	ID                 int64
	JamaahID           int64
	PaketUmrahID       int64
	TanggalPendaftaran time.Time
	Status             string
	Catatan            string
	CreatedAt          time.Time
	UpdatedAt          time.Time

	Jamaah             *Jamaah
	PaketUmrah         *PaketUmrah
	PembayaranTerakhir *Pembayaran
}

func (p *Pendaftaran) StatusLabel() string {
	switch p.Status {
	case "draft":
		return "Draft"
	case "pending":
		return "Pending"
	case "aktif":
		return "Aktif"
	case "selesai":
		return "Selesai"
	case "batal":
		return "Batal"
	default:
		if p.Status == "" {
			return "-"
		}
		return strings.ToUpper(p.Status[:1]) + p.Status[1:]
	}
}

type Pembayaran struct {
	ID              int64
	PendaftaranID   int64
	Metode          string
	Jumlah          float64
	BiayaAdmin      float64
	Total           float64
	BuktiPembayaran string
	TanggalBayar    *time.Time
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time

	Pendaftaran *Pendaftaran
}

func (p *Pembayaran) StatusLabel() string {
	switch p.Status {
	case "menunggu":
		return "Menunggu Verifikasi"
	case "terverifikasi":
		return "Terverifikasi"
	case "ditolak":
		return "Ditolak"
	default:
		if p.Status == "" {
			return "-"
		}
		return strings.ToUpper(p.Status[:1]) + p.Status[1:]
	}
}

type PageLink struct {
	Label   string
	URL     string
	Active  bool
	Enabled bool
}

type Pagination struct {
	Page       int
	PerPage    int
	Total      int
	TotalPages int
	Links      []PageLink
	HasPrev    bool
	HasNext    bool
	PrevURL    string
	NextURL    string
}

func formatInt(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
