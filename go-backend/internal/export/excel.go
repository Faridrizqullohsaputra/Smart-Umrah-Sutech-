package export

import (
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"
	"smart-umrah-go/internal/models"
)

func PembayaranExcel(rows []models.Pembayaran) ([]byte, string, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Pembayaran"
	idx, err := f.NewSheet(sheet)
	if err != nil {
		return nil, "", err
	}
	f.DeleteSheet("Sheet1")
	f.SetActiveSheet(idx)

	headers := []string{
		"No",
		"Nama Jamaah",
		"Email",
		"Telepon",
		"Paket Umrah",
		"Metode Bayar",
		"Harga Paket",
		"Biaya Admin",
		"Total",
		"Tanggal Bayar",
		"Status",
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"0C8A63"}, Pattern: 1},
	})
	if err != nil {
		return nil, "", err
	}

	for col, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
		_ = f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	for i, p := range rows {
		r := i + 2
		nama, email, telp, paket := "-", "-", "-", "-"
		if p.Pendaftaran != nil {
			if p.Pendaftaran.Jamaah != nil {
				nama = p.Pendaftaran.Jamaah.Nama
				if p.Pendaftaran.Jamaah.Email != "" {
					email = p.Pendaftaran.Jamaah.Email
				}
				if p.Pendaftaran.Jamaah.Telepon != "" {
					telp = p.Pendaftaran.Jamaah.Telepon
				}
			}
			if p.Pendaftaran.PaketUmrah != nil {
				paket = p.Pendaftaran.PaketUmrah.Nama
			}
		}
		tglBayar := "-"
		if p.TanggalBayar != nil {
			tglBayar = p.TanggalBayar.Format("02-01-2006")
		}

		vals := []any{
			i + 1,
			nama,
			email,
			telp,
			paket,
			p.Metode,
			p.Jumlah,
			p.BiayaAdmin,
			p.Total,
			tglBayar,
			p.StatusLabel(),
		}
		for col, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(col+1, r)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}

	widths := map[string]float64{
		"A": 6, "B": 24, "C": 26, "D": 16, "E": 20, "F": 24,
		"G": 16, "H": 14, "I": 16, "J": 15, "K": 22,
	}
	for col, w := range widths {
		_ = f.SetColWidth(sheet, col, col, w)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}
	filename := fmt.Sprintf("laporan-pembayaran-%s.xlsx", time.Now().Format("2006-01-02"))
	return buf.Bytes(), filename, nil
}
