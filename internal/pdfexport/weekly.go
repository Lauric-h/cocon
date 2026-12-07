package pdfexport

import (
	"bytes"
	"cocon/internal/handlers/view"

	"codeberg.org/go-pdf/fpdf"
)

const (
	marginX   = 15.0
	leftWidth = 180.0
)

func BuildWeeklySummary(weekRangeLabel string, days []view.WeeklySummaryDay) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(marginX, marginX, marginX)
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 10, tr("Semaine du "+weekRangeLabel), "", 1, "C", false, 0, "")

	y := pdf.GetY() + 6
	writeDaysColumn(pdf, tr, marginX, y, days)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeDaysColumn écrit la colonne des jours à partir de (x, y), et renvoie le y final atteint.
func writeDaysColumn(pdf *fpdf.Fpdf, tr func(string) string, x, y float64, days []view.WeeklySummaryDay) float64 {
	for _, day := range days {
		pdf.SetXY(x, y)
		pdf.SetFont("Helvetica", "B", 11)
		pdf.CellFormat(leftWidth, 6, tr(day.DayName+" "+day.DateLabel), "", 0, "L", false, 0, "")
		y += 6

		for _, ev := range day.Events {
			pdf.SetXY(x, y)
			pdf.SetFont("Helvetica", "B", 9)
			pdf.SetTextColor(196, 96, 58) // terracotta
			pdf.CellFormat(leftWidth, 5, tr(ev.Title+" @ "+ev.TimeLabel), "", 0, "L", false, 0, "")
			pdf.SetTextColor(0, 0, 0)
			y += 5
		}

		pdf.SetFont("Helvetica", "", 10)
		for _, line := range []string{
			"Matin : " + orDash(day.Breakfast),
			"Midi : " + orDash(day.Lunch),
			"Soir : " + orDash(day.Dinner),
		} {
			pdf.SetXY(x, y)
			pdf.CellFormat(leftWidth, 5, tr(line), "", 0, "L", false, 0, "")
			y += 5
		}
		y += 4 // espace entre deux jours
	}
	return y
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
