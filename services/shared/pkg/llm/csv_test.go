package llm

import (
	"strings"
	"testing"
)

var shipmentCSV = CSVSpec{Columns: []CSVColumn{
	{Name: "shipment_id", Type: CSVString, Required: true},
	{Name: "weight_kg", Type: CSVNumber},
	{Name: "pieces", Type: CSVInt},
	{Name: "on_time", Type: CSVBool},
	{Name: "shipped", Type: CSVDate},
}}

func TestValidateCSVAcceptsConformingFile(t *testing.T) {
	data := "shipment_id,weight_kg,pieces,on_time,shipped\nSHP-1,12.5,3,true,2026-11-01\nSHP-2,,1,false,\n"
	if v, err := ValidateCSV([]byte(data), shipmentCSV); err != nil {
		t.Fatalf("valid CSV rejected: %v", v)
	}
}

func TestValidateCSVViolations(t *testing.T) {
	cases := []struct {
		name, data, want string
	}{
		{"header order", "weight_kg,shipment_id,pieces,on_time,shipped\nSHP-1,1,1,true,2026-11-01\n", `column 1 is "weight_kg"`},
		{"missing column", "shipment_id,weight_kg,pieces,on_time\nSHP-1,1,1,true\n", "header has 4 columns, want 5"},
		{"field count", "shipment_id,weight_kg,pieces,on_time,shipped\nSHP-1,1,1\n", "line 2: 3 fields, want 5"},
		{"int", "shipment_id,weight_kg,pieces,on_time,shipped\nSHP-1,1,2.5,true,2026-11-01\n", `column "pieces": not a valid int`},
		{"number", "shipment_id,weight_kg,pieces,on_time,shipped\nSHP-1,heavy,2,true,2026-11-01\n", `column "weight_kg": not a valid number`},
		{"bool", "shipment_id,weight_kg,pieces,on_time,shipped\nSHP-1,1,2,maybe,2026-11-01\n", `column "on_time": not a valid bool`},
		{"date", "shipment_id,weight_kg,pieces,on_time,shipped\nSHP-1,1,2,true,01.11.2026\n", `column "shipped": not a valid date`},
		{"required", "shipment_id,weight_kg,pieces,on_time,shipped\n,1,2,true,2026-11-01\n", `column "shipment_id": required value is empty`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v, err := ValidateCSV([]byte(tc.data), shipmentCSV)
			if err == nil || !strings.Contains(strings.Join(v, "\n"), tc.want) {
				t.Fatalf("violations = %v, want one containing %q", v, tc.want)
			}
		})
	}
}

func TestValidateCSVNeverEchoesCellValues(t *testing.T) {
	secret := "12345678901" // looks like a TCKN
	data := "shipment_id,weight_kg,pieces,on_time,shipped\nSHP-1,1," + secret + "x,true,2026-11-01\n"
	v, _ := ValidateCSV([]byte(data), shipmentCSV)
	if strings.Contains(strings.Join(v, " "), secret) {
		t.Fatalf("violation text leaked a cell value: %v", v)
	}
}

func TestValidateCSVDelimiterAndLimits(t *testing.T) {
	spec := CSVSpec{Columns: []CSVColumn{{Name: "a", Type: CSVInt}, {Name: "b"}}, Delimiter: ";", MaxRows: 1}
	if v, err := ValidateCSV([]byte("a;b\n1;x\n"), spec); err != nil {
		t.Fatalf("semicolon CSV rejected: %v", v)
	}
	if v, _ := ValidateCSV([]byte("a;b\n1;x\n2;y\n"), spec); len(v) == 0 {
		t.Fatal("MaxRows not enforced")
	}
	if _, err := ValidateCSV([]byte("a\n"), CSVSpec{Columns: spec.Columns, Delimiter: "ab"}); err == nil {
		t.Fatal("multi-character delimiter accepted")
	}
	if _, err := ValidateCSV([]byte("a\n"), CSVSpec{Columns: []CSVColumn{{Name: "a", Type: "uuid"}}}); err == nil {
		t.Fatal("unknown column type accepted")
	}
	if v, _ := ValidateCSV([]byte("  \n"), spec); len(v) == 0 {
		t.Fatal("empty CSV accepted")
	}
}
