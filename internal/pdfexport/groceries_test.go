package pdfexport

import (
	"cocon/internal/models"
	"os"
	"strings"
	"testing"

	"github.com/ledongthuc/pdf"
)

func TestBuildGroceryListExportsOnlyUncheckedItems(t *testing.T) {
	quantity := 2
	pdfBytes, err := BuildGroceryList([]models.GroceryItem{
		{Name: "Pommes", Quantity: &quantity},
		{Name: "Lait", Checked: true},
	})
	if err != nil {
		t.Fatal(err)
	}

	path := t.TempDir() + "/courses.pdf"
	if err := os.WriteFile(path, pdfBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	file, reader, err := pdf.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	text, err := reader.Page(1).GetPlainText(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "Pommes") || !strings.Contains(text, "2") {
		t.Fatalf("missing unchecked item or quantity: %q", text)
	}
	if strings.Contains(text, "Lait") {
		t.Fatalf("checked item exported: %q", text)
	}
}
