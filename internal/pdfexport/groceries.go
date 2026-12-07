package pdfexport

import (
	"bytes"
	"cocon/internal/models"
	"fmt"

	"codeberg.org/go-pdf/fpdf"
)

func BuildGroceryList(items []models.GroceryItem) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(marginX, marginX, marginX)
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(0, 10, tr("Liste de courses"), "", 1, "L", false, 0, "")
	pdf.Ln(4)
	pdf.SetFont("Helvetica", "", 11)

	count := 0
	for _, item := range items {
		if item.Checked {
			continue
		}
		line := "• " + item.Name
		if item.Quantity != nil {
			line += fmt.Sprintf(" ×%d", *item.Quantity)
		}
		pdf.MultiCell(leftWidth, 7, tr(line), "", "L", false)
		count++
	}
	if count == 0 {
		pdf.CellFormat(0, 7, tr("Aucun article à acheter."), "", 1, "L", false, 0, "")
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
