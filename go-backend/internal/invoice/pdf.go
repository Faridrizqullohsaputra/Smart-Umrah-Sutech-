package invoice

import (
	"bytes"
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"
	"smart-umrah-go/internal/models"
	"smart-umrah-go/internal/render"
)

var indoMonthsLong = map[time.Month]string{
	time.January: "Januari", time.February: "Februari", time.March: "Maret", time.April: "April",
	time.May: "Mei", time.June: "Juni", time.July: "Juli", time.August: "Agustus",
	time.September: "September", time.October: "Oktober", time.November: "November", time.December: "Desember",
}

func fmtDateLong(t time.Time) string {
	return fmt.Sprintf("%02d %s %d", t.Day(), indoMonthsLong[t.Month()], t.Year())
}

func GeneratePembayaranPDF(p *models.Pembayaran) ([]byte, string, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(16, 16, 16)
	pdf.AddPage()

	jamaahNama := "-"
	jamaahEmail := "-"
	jamaahTelp := "-"
	jamaahAlamat := ""
	paketNama := "-"
	paketDurasi := "-"
	paketHotel := "-"
	paketMaskapai := "-"

	if p.Pendaftaran != nil {
		if p.Pendaftaran.Jamaah != nil {
			jamaahNama = p.Pendaftaran.Jamaah.Nama
			if p.Pendaftaran.Jamaah.Email != "" {
				jamaahEmail = p.Pendaftaran.Jamaah.Email
			}
			if p.Pendaftaran.Jamaah.Telepon != "" {
				jamaahTelp = p.Pendaftaran.Jamaah.Telepon
			}
			jamaahAlamat = p.Pendaftaran.Jamaah.Alamat
		}
		if p.Pendaftaran.PaketUmrah != nil {
			paketNama = p.Pendaftaran.PaketUmrah.Nama
			paketDurasi = p.Pendaftaran.PaketUmrah.DurasiText()
			if p.Pendaftaran.PaketUmrah.Hotel != "" {
				paketHotel = p.Pendaftaran.PaketUmrah.Hotel
			}
			if p.Pendaftaran.PaketUmrah.Maskapai != "" {
				paketMaskapai = p.Pendaftaran.PaketUmrah.Maskapai
			}
		}
	}

	// Brand logo square
	pdf.SetFillColor(12, 138, 99)
	pdf.RoundedRect(16, 16, 14, 14, 2.5, "1234", "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 16)
	pdf.SetXY(16, 19.5)
	pdf.CellFormat(14, 7, "M", "", 0, "C", false, 0, "")

	// Brand text
	pdf.SetTextColor(12, 138, 99)
	pdf.SetFont("Arial", "B", 16)
	pdf.SetXY(34, 16)
	pdf.Cell(80, 7, "Smart Umrah")
	pdf.SetTextColor(107, 122, 112)
	pdf.SetFont("Arial", "", 8.5)
	pdf.SetXY(34, 23)
	pdf.Cell(80, 4, "Travel Umrah Resmi & Terpercaya")
	pdf.SetXY(34, 27)
	pdf.Cell(80, 4, "support@smartumrah.id  |  +62 812-3456-7890")

	// Invoice Meta (right)
	pdf.SetTextColor(12, 138, 99)
	pdf.SetFont("Arial", "B", 19)
	pdf.SetXY(120, 16)
	pdf.CellFormat(74, 8, "INVOICE", "", 1, "R", false, 0, "")
	pdf.SetTextColor(75, 85, 99)
	pdf.SetFont("Arial", "", 9)
	pdf.SetX(120)
	pdf.CellFormat(74, 5, fmt.Sprintf("No: INV-%05d", p.ID), "", 1, "R", false, 0, "")
	pdf.SetX(120)
	pdf.CellFormat(74, 5, "Tanggal: "+fmtDateLong(p.CreatedAt), "", 1, "R", false, 0, "")
	pdf.SetX(120)
	pdf.CellFormat(74, 5, "Jatuh Tempo: 24 jam sejak terbit", "", 1, "R", false, 0, "")

	// Divider line
	pdf.SetDrawColor(12, 138, 99)
	pdf.SetLineWidth(0.8)
	pdf.Line(16, 37, 194, 37)

	// Info two columns
	pdf.SetY(44)
	pdf.SetTextColor(12, 138, 99)
	pdf.SetFont("Arial", "B", 8)
	pdf.Cell(90, 5, "DIBEBANKAN KEPADA")
	pdf.Cell(88, 5, "PERJALANAN")
	pdf.Ln(5.5)

	yStart := pdf.GetY()
	pdf.SetTextColor(27, 27, 24)
	pdf.SetFont("Arial", "B", 10.5)
	pdf.Cell(90, 5.5, jamaahNama)
	pdf.Ln(5.5)
	pdf.SetFont("Arial", "", 9.5)
	pdf.Cell(90, 5, jamaahEmail)
	pdf.Ln(5)
	pdf.Cell(90, 5, jamaahTelp)
	pdf.Ln(5)
	if jamaahAlamat != "" {
		pdf.MultiCell(86, 4.8, jamaahAlamat, "", "L", false)
	}
	yLeftEnd := pdf.GetY()

	pdf.SetXY(106, yStart)
	pdf.SetFont("Arial", "B", 10.5)
	pdf.Cell(88, 5.5, paketNama)
	pdf.SetXY(106, yStart+5.5)
	pdf.SetFont("Arial", "", 9.5)
	pdf.Cell(88, 5, paketDurasi)
	pdf.SetXY(106, yStart+10.5)
	pdf.MultiCell(88, 4.8, fmt.Sprintf("Hotel: %s | %s", paketHotel, paketMaskapai), "", "L", false)
	yRightEnd := pdf.GetY()

	nextY := yLeftEnd
	if yRightEnd > nextY {
		nextY = yRightEnd
	}
	pdf.SetY(nextY + 8)

	// Table section
	pdf.SetTextColor(75, 85, 99)
	pdf.SetFont("Arial", "B", 9)
	pdf.Cell(0, 6, "RINCIAN PEMBAYARAN")
	pdf.Ln(7)

	pdf.SetFillColor(12, 138, 99)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 9.5)
	pdf.CellFormat(128, 9, "  Deskripsi", "", 0, "L", true, 0, "")
	pdf.CellFormat(50, 9, "Jumlah  ", "", 1, "R", true, 0, "")

	pdf.SetDrawColor(232, 238, 233)
	pdf.SetLineWidth(0.3)
	pdf.SetTextColor(27, 27, 24)
	pdf.SetFont("Arial", "", 9.5)
	pdf.CellFormat(128, 9, "  Paket Umrah - "+paketNama, "B", 0, "L", false, 0, "")
	pdf.CellFormat(50, 9, "Rp "+render.FormatNumber(p.Jumlah)+"  ", "B", 1, "R", false, 0, "")

	pdf.CellFormat(128, 9, "  Biaya Admin", "B", 0, "L", false, 0, "")
	pdf.CellFormat(50, 9, "Rp "+render.FormatNumber(p.BiayaAdmin)+"  ", "B", 1, "R", false, 0, "")

	pdf.SetDrawColor(12, 138, 99)
	pdf.SetLineWidth(0.6)
	pdf.SetFillColor(240, 245, 243)
	pdf.SetTextColor(12, 138, 99)
	pdf.SetFont("Arial", "B", 11.5)
	pdf.CellFormat(128, 11, "Total Pembayaran  ", "T", 0, "R", true, 0, "")
	pdf.CellFormat(50, 11, "Rp "+render.FormatNumber(p.Total)+"  ", "T", 1, "R", true, 0, "")

	// Status badge
	pdf.Ln(8)
	pdf.SetTextColor(12, 138, 99)
	pdf.SetFont("Arial", "B", 8)
	pdf.Cell(0, 5, "STATUS PEMBAYARAN")
	pdf.Ln(6)

	badgeText := "Menunggu Verifikasi"
	bgR, bgG, bgB := 255, 244, 230
	txR, txG, txB := 180, 83, 9
	if p.Status == "terverifikasi" {
		badgeText = "Terverifikasi"
		bgR, bgG, bgB = 232, 245, 240
		txR, txG, txB = 12, 138, 99
	} else if p.Status == "ditolak" {
		badgeText = "Ditolak"
		bgR, bgG, bgB = 255, 230, 230
		txR, txG, txB = 212, 72, 60
	}
	pdf.SetFillColor(bgR, bgG, bgB)
	pdf.SetTextColor(txR, txG, txB)
	pdf.SetFont("Arial", "B", 9.5)
	pdf.CellFormat(48, 8, badgeText, "", 1, "C", true, 0, "")

	pdf.Ln(3)
	pdf.SetTextColor(75, 85, 99)
	pdf.SetFont("Arial", "", 9.5)
	pdf.Cell(0, 5, "Metode Pembayaran: "+p.Metode)
	pdf.Ln(10)

	// Note box
	noteY := pdf.GetY()
	pdf.SetFillColor(247, 250, 247)
	pdf.Rect(16, noteY, 178, 16, "F")
	pdf.SetFillColor(12, 138, 99)
	pdf.Rect(16, noteY, 1.5, 16, "F")
	pdf.SetXY(21, noteY+3)
	pdf.SetTextColor(92, 114, 100)
	pdf.SetFont("Arial", "", 8.5)
	pdf.MultiCell(168, 4.5, "Catatan: Selesaikan pembayaran dalam 24 jam untuk menghindari pembatalan otomatis. Bukti pembayaran ini merupakan dokumen resmi dari Smart Umrah. Simpan sebagai bukti transaksi Anda.", "", "L", false)

	// Signature blocks
	pdf.SetY(noteY + 34)
	pdf.SetTextColor(75, 85, 99)
	pdf.SetFont("Arial", "", 9.5)
	pdf.CellFormat(60, 5, "Jamaah,", "", 0, "C", false, 0, "")
	pdf.Cell(58, 5, "")
	pdf.CellFormat(60, 5, "Hormat Kami,", "", 1, "C", false, 0, "")
	pdf.Cell(118, 5, "")
	pdf.CellFormat(60, 5, fmtDateLong(p.CreatedAt), "", 1, "C", false, 0, "")
	pdf.Ln(20)
	pdf.SetDrawColor(27, 27, 24)
	pdf.SetLineWidth(0.3)
	pdf.SetTextColor(27, 27, 24)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(60, 7, jamaahNama, "T", 0, "C", false, 0, "")
	pdf.Cell(58, 7, "")
	pdf.CellFormat(60, 7, "Smart Umrah", "T", 1, "C", false, 0, "")

	// Doc foot
	pdf.SetY(268)
	pdf.SetDrawColor(232, 238, 233)
	pdf.Line(16, 266, 194, 266)
	pdf.SetTextColor(156, 169, 162)
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(0, 6, "Dokumen ini dibuat secara elektronik melalui sistem Smart Umrah  |  Halaman 1 dari 1", "", 0, "C", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, "", err
	}
	filename := fmt.Sprintf("invoice-%05d.pdf", p.ID)
	return buf.Bytes(), filename, nil
}
