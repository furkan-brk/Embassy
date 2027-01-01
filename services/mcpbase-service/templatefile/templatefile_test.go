package templatefile

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/charmap"
)

// check converts the file, then has the node's own validators accept the
// template together with every row of the file.
func check(t *testing.T, in Input) Draft {
	t.Helper()
	d, rows, err := convert(in)
	require.NoError(t, err)
	spec := d.Spec()
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	if spec.Delimiter != "" {
		w.Comma = rune(spec.Delimiter[0])
	}
	var header []string
	for _, c := range spec.Columns {
		header = append(header, c.Name)
	}
	require.NoError(t, w.Write(header))
	require.NoError(t, w.WriteAll(rows))
	require.NoError(t, embassyfed.ValidateTemplate(embassyfed.TemplateDef{
		TemplateID: d.TemplateID, Name: d.Name, Format: "csv", CSV: &spec, MaxBytes: 1 << 20,
	}, b.Bytes()))
	require.Empty(t, llm.ValidateReportCSV(b.Bytes(), spec).Violations)
	return d
}

func col(t *testing.T, d Draft, name string) Column {
	t.Helper()
	for _, c := range d.Columns {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no column %q in %+v", name, d.Columns)
	return Column{}
}

func book(t *testing.T, fill func(f *excelize.File)) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	fill(f)
	b, err := f.WriteToBuffer()
	require.NoError(t, err)
	return b.Bytes()
}

func set(t *testing.T, f *excelize.File, sheet, at string, values ...any) {
	t.Helper()
	require.NoError(t, f.SetSheetRow(sheet, at, &values))
}

func TestTurkishExcelCSV(t *testing.T) {
	src := "Ürün Kodu;Şube;Stok;Birim Fiyat;Tarih;Aktif;Açıklama\r\n" +
		"007;İzmir;1.250;1.234,56;18.12.2026;Evet;\r\n" +
		"012;Muğla;40;9,90;5.1.2027;Hayır;acil\r\n" +
		"Toplam;;1.290;;;;\r\n"
	raw, err := charmap.Windows1254.NewEncoder().Bytes([]byte(src))
	require.NoError(t, err)
	d := check(t, Input{Filename: "Şube_Stok-Raporu.csv", Data: raw})

	require.Equal(t, "Şube Stok Raporu", d.Name)
	require.Equal(t, "sube-stok-raporu", d.TemplateID)
	require.Equal(t, ";", d.Delimiter)
	require.Equal(t, ",", d.DecimalSeparator)
	require.Equal(t, 2, d.Rows)
	require.Equal(t, []string{NoteTotalRow}, d.Notes)
	require.Equal(t, []Column{
		{Name: "Ürün Kodu", Type: "string", Required: true, Sample: "007", Notes: []string{NoteCode}},
		{Name: "Şube", Type: "string", Required: true, Sample: "İzmir"},
		{Name: "Stok", Type: "int", Required: true, Sample: "1250"},
		{Name: "Birim Fiyat", Type: "decimal", Required: true, Sample: "1234,56"},
		{Name: "Tarih", Type: "date", Required: true, Sample: "2026-12-18", Notes: []string{NoteDateFormat}},
		{Name: "Aktif", Type: "bool", Required: true, Sample: "true", Notes: []string{NoteBoolWords}},
		{Name: "Açıklama", Type: "string", Sample: "acil"},
	}, d.Columns)
}

func TestCSVDetails(t *testing.T) {
	t.Run("English numbers and month-first dates", func(t *testing.T) {
		d := check(t, Input{Filename: "a.csv", Data: []byte("sku,price,day\nA,\"1,234.50\",12/18/2026\nB,2.25,1/5/2027\n")})
		require.Empty(t, d.Delimiter)
		require.Equal(t, "number", col(t, d, "price").Type)
		require.Equal(t, "1234.50", col(t, d, "price").Sample)
		require.Equal(t, "2026-12-18", col(t, d, "day").Sample)
	})
	t.Run("A lone 1.234 is flagged", func(t *testing.T) {
		d := check(t, Input{Filename: "a.csv", Data: []byte("sku,adet\nA,1.234\n")})
		require.Contains(t, col(t, d, "adet").Notes, NoteAmbiguous)
	})
	t.Run("Empty and repeated names", func(t *testing.T) {
		d := check(t, Input{Filename: "a.csv", Data: []byte("ad,,Ad,bos\nx,y,z,\n")})
		require.Equal(t, []string{"ad", "column_2", "Ad_2", "bos"}, []string{d.Columns[0].Name, d.Columns[1].Name, d.Columns[2].Name, d.Columns[3].Name})
		require.Equal(t, []string{NoteUnnamed}, d.Columns[1].Notes)
		require.Equal(t, []string{NoteDuplicate}, d.Columns[2].Notes)
		require.Equal(t, []string{NoteEmpty}, d.Columns[3].Notes)
		require.False(t, d.Columns[3].Required)
	})
	t.Run("Mixed values, times and long numbers stay text", func(t *testing.T) {
		d := check(t, Input{Filename: "a.csv", Data: []byte("m,z,n\n1,2026-01-02 10:30,12345678901234567\nyok,2026-01-03 11:00,2\n")})
		require.Equal(t, []string{NoteMixed}, col(t, d, "m").Notes)
		require.Equal(t, []string{NoteDateTime}, col(t, d, "z").Notes)
		require.Equal(t, []string{NoteCode}, col(t, d, "n").Notes)
		for _, c := range d.Columns {
			require.Equal(t, "string", c.Type)
		}
	})
	t.Run("Personal data is marked and masked", func(t *testing.T) {
		d := check(t, Input{Filename: "a.csv", Data: []byte("musteri,adet\nayse@example.com,1\n")})
		c := col(t, d, "musteri")
		require.Contains(t, c.Notes, NotePersonal)
		require.NotContains(t, c.Sample, "ayse")
		for _, h := range d.HeaderChoices {
			require.NotContains(t, h.Text, "ayse")
		}
	})
	t.Run("Excel's sep line and the chosen header row", func(t *testing.T) {
		in := Input{Filename: "a.csv", Data: []byte("sep=;\nDepo raporu;;\n\nsku;depo;adet\nA;X;1\n")}
		d := check(t, in)
		require.Equal(t, 4, d.HeaderRow)
		require.Equal(t, ";", d.Delimiter)
		in.HeaderRow = 2
		d = check(t, in)
		require.Equal(t, 2, d.HeaderRow)
		in.HeaderRow = 3
		_, err := Convert(in)
		require.ErrorIs(t, err, ErrHeaderRow)
	})
	t.Run("Only a header", func(t *testing.T) {
		d, err := Convert(Input{Filename: "a.csv", Data: []byte("sku,adet\n")})
		require.NoError(t, err)
		require.Equal(t, []string{NoteNoRows}, d.Notes)
		require.Len(t, d.Columns, 2)
		require.False(t, d.Columns[0].Required)
	})
}

func TestWorkbook(t *testing.T) {
	data := book(t, func(f *excelize.File) {
		require.NoError(t, f.SetSheetName("Sheet1", "Kapak"))
		_, err := f.NewSheet("Stok")
		require.NoError(t, err)
		_, err = f.NewSheet("Boş")
		require.NoError(t, err)
		set(t, f, "Kapak", "A1", "Başlık", "Değer")
		set(t, f, "Kapak", "A2", "x", 1)

		s := "Stok"
		set(t, f, s, "A1", "Haftalık Stok Raporu")
		require.NoError(t, f.MergeCell(s, "A1", "F1"))
		set(t, f, s, "A3", "Depo", "SKU", "Tarih", "Stok", nil, "Onay")
		set(t, f, s, "A4", nil, nil, nil, "mevcut", "rezerve", nil)
		require.NoError(t, f.MergeCell(s, "D3", "E3"))
		for _, c := range []string{"A", "B", "C", "F"} {
			require.NoError(t, f.MergeCell(s, c+"3", c+"4"))
		}
		day := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
		set(t, f, s, "A5", "İzmir", "0042", day, 1250, 12.5, true)
		set(t, f, s, "A6", nil, "0043", day, 8, 3, false)
		require.NoError(t, f.MergeCell(s, "A5", "A6"))
		set(t, f, s, "A7", "Genel Toplam", nil, nil, 1258, 15.5, nil)
		set(t, f, s, "A9", "Hazırlayan: depo")
	})

	d := check(t, Input{Filename: "r.xlsx", Data: data, Sheet: "Stok"})
	require.Equal(t, []string{"Kapak", "Stok"}, d.Sheets)
	require.Equal(t, 3, d.HeaderRow)
	require.Equal(t, 2, d.Rows)
	require.ElementsMatch(t, []string{NoteTwoHeader, NoteTotalRow}, d.Notes)
	require.Equal(t, []Column{
		{Name: "Depo", Type: "string", Required: true, Sample: "İzmir"},
		{Name: "SKU", Type: "string", Required: true, Sample: "0042", Notes: []string{NoteCode}},
		{Name: "Tarih", Type: "date", Required: true, Sample: "2026-12-18"},
		{Name: "Stok mevcut", Type: "int", Required: true, Sample: "1250"},
		{Name: "Stok rezerve", Type: "number", Required: true, Sample: "12.5"},
		{Name: "Onay", Type: "bool", Required: true, Sample: "true"},
	}, d.Columns)

	d = check(t, Input{Filename: "r.xlsx", Data: data})
	require.Equal(t, "Kapak", d.Sheet)
	_, err := Convert(Input{Filename: "r.xlsx", Data: data, Sheet: "Boş"})
	require.ErrorIs(t, err, ErrSheet)
}

func TestRefusedFiles(t *testing.T) {
	ole := "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"
	far := book(t, func(f *excelize.File) {
		set(t, f, "Sheet1", "A1", "a", "b")
		set(t, f, "Sheet1", "A200000", 1)
	})
	wide := book(t, func(f *excelize.File) { set(t, f, "Sheet1", "ZZ1", "a") })
	macro := book(t, func(f *excelize.File) {
		set(t, f, "Sheet1", "A1", "a")
		f.Pkg.Store("xl/vbaProject.bin", []byte("x"))
	})
	locked := excelize.NewFile()
	require.NoError(t, locked.SetCellValue("Sheet1", "A1", "a"))
	var secret bytes.Buffer
	require.NoError(t, locked.Write(&secret, excelize.Options{Password: "p"}))

	for name, c := range map[string]struct {
		file string
		data string
		want error
	}{
		"nothing":        {"a.csv", "", ErrEmpty},
		"blank":          {"a.csv", "\n ; ; \n", ErrEmpty},
		"no text":        {"a.csv", "a\x00b", ErrUnreadable},
		"other type":     {"a.pdf", "%PDF", ErrUnsupported},
		"old workbook":   {"a.xls", ole, ErrOldExcel},
		"renamed old":    {"a.xlsx", ole, ErrOldExcel},
		"password":       {"a.xlsx", secret.String(), ErrEncrypted},
		"macro name":     {"a.xlsm", "PK", ErrMacros},
		"macro content":  {"a.xlsx", string(macro), ErrMacros},
		"broken":         {"a.xlsx", "PK\x03\x04broken", ErrUnreadable},
		"text as xlsx":   {"a.xlsx", "a,b", ErrUnreadable},
		"too many rows":  {"a.xlsx", string(far), ErrTooLarge},
		"too many cols":  {"a.xlsx", string(wide), ErrTooLarge},
		"too many bytes": {"a.csv", strings.Repeat("a", MaxBytes+1), ErrTooLarge},
		"long csv":       {"a.csv", "a\n" + strings.Repeat("1\n", maxRows+1), ErrTooLarge},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Convert(Input{Filename: c.file, Data: []byte(c.data)})
			require.ErrorIs(t, err, c.want)
		})
	}
}

func TestLargeWorkbookIsQuick(t *testing.T) {
	data := book(t, func(f *excelize.File) {
		w, err := f.NewStreamWriter("Sheet1")
		require.NoError(t, err)
		require.NoError(t, w.SetRow("A1", []any{"a", "b", "c", "d", "e"}))
		for i := 2; i <= 20_000; i++ {
			at, _ := excelize.CoordinatesToCellName(1, i)
			require.NoError(t, w.SetRow(at, []any{i, 1.5, "x", true, "01"}))
		}
		require.NoError(t, w.Flush())
	})
	start := time.Now()
	d, err := Convert(Input{Filename: "a.xlsx", Data: data})
	require.NoError(t, err)
	require.Equal(t, 19_999, d.Rows)
	t.Logf("%d KiB in %s", len(data)>>10, time.Since(start))
	require.Less(t, time.Since(start), 20*time.Second)
}
