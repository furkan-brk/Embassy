package reportxlsx

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func open(t *testing.T, format, content string, m Meta) *excelize.File {
	t.Helper()
	raw, err := Build(format, []byte(content), m)
	require.NoError(t, err)
	f, err := excelize.OpenReader(bytes.NewReader(raw))
	require.NoError(t, err)
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func rows(t *testing.T, f *excelize.File, sheet string) [][]string {
	t.Helper()
	r, err := f.GetRows(sheet)
	require.NoError(t, err)
	return r
}

func TestDemoReports(t *testing.T) {
	example := func(name string) string {
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "dev", "embassy", "demo-templates", name+".example.json"))
		if errors.Is(err, os.ErrNotExist) {
			t.Skip("demo templates are outside this build context")
		}
		require.NoError(t, err)
		return string(raw)
	}
	f := open(t, "json", example("stok-yenileme"), Meta{ReportID: "0xab", ContentHash: "0xcd", Turkish: true})
	require.Equal(t, []string{"Rapor", "kalemler", "Doğrulama"}, f.GetSheetList())
	require.Equal(t, []string{"rapor_tarihi", "2026-12-18"}, rows(t, f, "Rapor")[1])
	require.Equal(t, [][]string{
		{"sku", "depo", "depo_stogu", "rezerve", "onerilen_sevkiyat"},
		{"SKU-401", "IZMIR-01", "8", "12", "54"},
	}, rows(t, f, "kalemler"))
	kind, err := f.GetCellType("kalemler", "C2")
	require.NoError(t, err)
	require.Equal(t, excelize.CellTypeUnset, kind, "a number, not text")
	require.Equal(t, []string{"Rapor kimliği", "0xab"}, rows(t, f, "Doğrulama")[1])

	f = open(t, "json", example("magaza-stok-ozeti"), Meta{})
	require.Equal(t, []string{"Kadıköy", "2", "SKU-101, SKU-204", "1340"}, rows(t, f, "magazalar")[1])

	f = open(t, "json", example("sevkiyat-durumu"), Meta{})
	require.Equal(t, []string{"Report", "Verification"}, f.GetSheetList())
	require.Equal(t, []string{"gecikenler", "SHP-0007, SHP-0019"}, rows(t, f, "Report")[4])
}

func TestNothingIsLost(t *testing.T) {
	f := open(t, "json", `{"a":{"b":1,"empty":{}},"none":null,"ok":true,"id":12345678901234567890,
		"list":[{"x":{"y":1},"x.y":2},{"z":[{"deep":"<&>"}]},"bare",null]}`, Meta{})
	require.Equal(t, [][]string{{"Field", "Value"}, {"a.b", "1"}, {"a.empty"}, {"none"}, {"ok", "TRUE"}, {"id", "12345678901234567890"}},
		rows(t, f, "Report"))
	require.Equal(t, [][]string{{"x.y", "x.y", "z", "Value"}, {"1", "2"}, {"", "", `[{"deep":"<&>"}]`}, {"", "", "", "bare"}},
		rows(t, f, "list")[:4])
}

func TestFormulaStaysText(t *testing.T) {
	for format, body := range map[string]string{"json": `[{"a":"=1+1","b":"x"}]`, "csv": "a,b\n=1+1,x\n"} {
		f := open(t, format, body, Meta{})
		formula, err := f.GetCellFormula("Report", "A2")
		require.NoError(t, err)
		require.Empty(t, formula)
		require.Equal(t, "=1+1", rows(t, f, "Report")[1][0])
	}
}

func TestCSVColumns(t *testing.T) {
	f := open(t, "csv", "\uFEFFkod;tutar;tel\r\n007;12.5;5321112233\r\n008;3.25;\r\n", Meta{})
	require.Equal(t, [][]string{{"kod", "tutar", "tel"}, {"007", "12.50", "5321112233"}, {"008", "3.25"}}, rows(t, f, "Report"))
	raw, err := f.GetCellValue("Report", "B2", excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	require.Equal(t, "12.5", raw)
}

func TestSheetNames(t *testing.T) {
	used := map[string]bool{}
	require.Equal(t, "a_b", sheetName("a/b", used))
	require.Equal(t, "A_B (2)", sheetName("A:B", used))
	long := strings.Repeat("ğ", 40)
	require.Len(t, []rune(sheetName(long, used)), 31)
	require.Len(t, []rune(sheetName(long, used)), 31)
	// A list called like the facts sheet still gets its own sheet.
	require.Equal(t, []string{"Report", "Report (2)", "Verification"}, open(t, "json", `{"n":1,"Report":[{"a":1}]}`, Meta{}).GetSheetList())
}

func TestRefusals(t *testing.T) {
	_, err := Build("text", []byte("hello"), Meta{})
	require.ErrorIs(t, err, ErrNotTable)
	_, err = Build("json", []byte(`{"a":`), Meta{})
	require.Error(t, err)
	_, err = Build("json", []byte(`{"a":"`+strings.Repeat("x", 40000)+`"}`), Meta{})
	require.ErrorIs(t, err, ErrTooLarge, "never cut short silently")
}
