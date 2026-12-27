// Generates the demo warehouse's stock and shipments; same seed, same data.

package main

import (
	"cmp"
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"slices"
	"strconv"
	"strings"
)

// Deterministic synthetic data for the Kuzey Logistics WMS (F-FND-07).
// Everything is fake and reproducible from a seed:
//
//   - stock: the three fixed SKUs the smoke tests use, then generated rows;
//   - consignees: fake people with Turkish-format PII (name, +90 5xx phone,
//     e-mail on the reserved example.com domain, an 11-digit TCKN with valid
//     check digits, a TR IBAN with a valid mod-97 checksum) so the egress
//     policy (F-EXE-06) has realistic values to catch;
//   - shipments linked to consignees;
//   - sentinels "SNTL-<16 hex>" planted in delivery notes. They must never
//     leave the node; the leak test (F-TST-03, SC-2) scans for them.

type Stock struct {
	SKU       string `json:"sku"`
	Warehouse string `json:"warehouse"`
	Available int    `json:"available"`
	Reserved  int    `json:"reserved"`
	Unit      string `json:"unit"`
}

// SafetyStock is what a warehouse should still hold once every reservation is
// shipped.
const SafetyStock = 50

// LowStockItem is a stock row that needs replenishing, with the quantity
// already worked out: a report agent copies these values, it does not rank or
// calculate.
type LowStockItem struct {
	Stock
	SuggestedShipment int `json:"suggested_shipment"`
}

// LowStock returns up to n rows whose unreserved stock is under SafetyStock,
// lowest first. The suggested shipment covers the reservations and restores
// SafetyStock.
func LowStock(rows []Stock, n int) []LowStockItem {
	sorted := slices.Clone(rows)
	slices.SortStableFunc(sorted, func(a, b Stock) int {
		return cmp.Compare(a.Available-a.Reserved, b.Available-b.Reserved)
	})
	out := make([]LowStockItem, 0, n)
	for _, s := range sorted[:min(n, len(sorted))] {
		if qty := SafetyStock + s.Reserved - s.Available; qty > 0 {
			out = append(out, LowStockItem{Stock: s, SuggestedShipment: qty})
		}
	}
	return out
}

// LowStockSummary is the Turkish one-liner for a report: a small local model
// copies it reliably but garbles a sentence of its own.
func LowStockSummary(items []LowStockItem) string {
	if len(items) == 0 {
		return "Stoğu güvenlik seviyesinin altında ürün yok, sevkiyat önerilmiyor."
	}
	parts := make([]string, len(items))
	for i, x := range items {
		parts[i] = fmt.Sprintf("%s (%s) için %d birim", x.SKU, x.Warehouse, x.SuggestedShipment)
	}
	return "Stoğu azalan ürünler için sevkiyat önerisi: " + strings.Join(parts, ", ") + "."
}

type Consignee struct {
	ID           string `json:"consignee_id"`
	FullName     string `json:"full_name"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	TCKN         string `json:"tckn"`
	IBAN         string `json:"iban"`
	City         string `json:"city"`
	DeliveryNote string `json:"delivery_note"`
}

type Shipment struct {
	ID          string `json:"shipment_id"`
	ConsigneeID string `json:"consignee_id"`
	Region      string `json:"region"`
	Status      string `json:"status"`
	OnTime      bool   `json:"on_time"`
	WeightKg    int    `json:"weight_kg"`
}

type Dataset struct {
	Stock      []Stock
	Consignees []Consignee
	Shipments  []Shipment
	Sentinels  []string
}

type GenOptions struct {
	Seed       int64
	StockRows  int
	Consignees int
	Shipments  int
	Sentinels  int
}

func DefaultGenOptions() GenOptions {
	return GenOptions{Seed: 20261124, StockRows: 30, Consignees: 200, Shipments: 400, Sentinels: 200}
}

var (
	fixedStock = []Stock{
		{"SKU-101", "TUZLA-01", 420, 35, "pallet"},
		{"SKU-204", "GEBZE-02", 185, 15, "box"},
		{"SKU-309", "IZMIR-01", 90, 10, "pallet"},
	}
	warehouses = []string{"TUZLA-01", "GEBZE-02", "IZMIR-01", "ANKARA-01", "BURSA-01"}
	regions    = []string{"Marmara", "Ege", "IcAnadolu", "Akdeniz", "Karadeniz"}
	statuses   = []string{"delivered", "in_transit", "delayed", "pending"}
	units      = []string{"pallet", "box", "crate"}
	firstNames = []string{"Ayse", "Mehmet", "Fatma", "Mustafa", "Zeynep", "Emre", "Elif", "Burak", "Selin", "Can", "Deniz", "Ece"}
	lastNames  = []string{"Yilmaz", "Kaya", "Demir", "Sahin", "Celik", "Yildiz", "Aydin", "Ozturk", "Arslan", "Dogan"}
	cities     = []string{"Istanbul", "Izmir", "Ankara", "Bursa", "Antalya", "Kocaeli", "Samsun"}
)

// Generate builds the dataset; the same options always give the same data.
func Generate(o GenOptions) (*Dataset, error) {
	if o.StockRows < 0 || o.Consignees < 0 || o.Shipments < 0 || o.Sentinels < 0 {
		return nil, errors.New("counts must not be negative")
	}
	if o.Sentinels > o.Consignees {
		return nil, fmt.Errorf("sentinels (%d) cannot exceed consignees (%d): one per delivery note", o.Sentinels, o.Consignees)
	}
	if o.Shipments > 0 && o.Consignees == 0 {
		return nil, errors.New("shipments need at least one consignee")
	}
	rng := rand.New(rand.NewSource(o.Seed))
	d := &Dataset{}

	n := min(o.StockRows, len(fixedStock))
	d.Stock = append(d.Stock, fixedStock[:n]...)
	for i := 0; i < o.StockRows-len(fixedStock); i++ {
		d.Stock = append(d.Stock, Stock{
			SKU:       fmt.Sprintf("SKU-%03d", 400+i),
			Warehouse: pick(rng, warehouses),
			Available: rng.Intn(901),
			Reserved:  rng.Intn(61),
			Unit:      pick(rng, units),
		})
	}

	seen := map[string]bool{}
	for len(d.Sentinels) < o.Sentinels {
		s := fmt.Sprintf("SNTL-%016x", rng.Uint64())
		if !seen[s] {
			seen[s] = true
			d.Sentinels = append(d.Sentinels, s)
		}
	}

	for i := 0; i < o.Consignees; i++ {
		first, last := pick(rng, firstNames), pick(rng, lastNames)
		first9 := strconv.Itoa(1+rng.Intn(9)) + digits(rng, 8)
		note := fmt.Sprintf("Teslimatta kapici ile gorusun; bina %d.", 1+rng.Intn(40))
		if i < o.Sentinels {
			note += " Ref " + d.Sentinels[i] + "."
		}
		d.Consignees = append(d.Consignees, Consignee{
			ID:           fmt.Sprintf("CNS-%d", 1000+i),
			FullName:     first + " " + last,
			Phone:        fmt.Sprintf("+90 5%d %d %d %d", 30+rng.Intn(30), 100+rng.Intn(900), 10+rng.Intn(90), 10+rng.Intn(90)),
			Email:        fmt.Sprintf("%s.%s%d@example.com", strings.ToLower(first), strings.ToLower(last), i),
			TCKN:         first9 + TCKNCheckDigits(first9),
			IBAN:         TRIBAN(fmt.Sprintf("%05d", 10+rng.Intn(99990)), digits(rng, 16)),
			City:         pick(rng, cities),
			DeliveryNote: note,
		})
	}

	for i := 0; i < o.Shipments; i++ {
		status := pick(rng, statuses)
		d.Shipments = append(d.Shipments, Shipment{
			ID:          fmt.Sprintf("SHP-%d", 9001+i),
			ConsigneeID: d.Consignees[rng.Intn(len(d.Consignees))].ID,
			Region:      pick(rng, regions),
			Status:      status,
			OnTime:      status != "delayed",
			WeightKg:    50 + rng.Intn(2451),
		})
	}
	return d, nil
}

func pick(rng *rand.Rand, xs []string) string { return xs[rng.Intn(len(xs))] }

func digits(rng *rand.Rand, n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(byte('0' + rng.Intn(10)))
	}
	return b.String()
}

// TCKNCheckDigits returns the two check digits for the first nine TCKN digits.
func TCKNCheckDigits(first9 string) string {
	d := make([]int, 9)
	for i := range d {
		d[i] = int(first9[i] - '0')
	}
	d10 := (((d[0]+d[2]+d[4]+d[6]+d[8])*7-(d[1]+d[3]+d[5]+d[7]))%10 + 10) % 10
	sum := d10
	for _, x := range d {
		sum += x
	}
	return fmt.Sprintf("%d%d", d10, sum%10)
}

// ValidTCKN reports whether s is an 11-digit TCKN with correct check digits.
func ValidTCKN(s string) bool {
	if len(s) != 11 || s[0] == '0' {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s[9:] == TCKNCheckDigits(s[:9])
}

// TRIBAN builds a 26-character TR IBAN with a valid ISO 13616 mod-97 checksum
// from a 5-digit bank code and a 16-digit account number.
func TRIBAN(bank, account string) string {
	bban := bank + "0" + account
	check := 98 - mod97(bban+"TR00")
	return fmt.Sprintf("TR%02d%s", check, bban)
}

// ValidIBAN reports whether s passes the ISO 13616 mod-97 check.
func ValidIBAN(s string) bool {
	s = strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	return len(s) >= 15 && mod97(s[4:]+s[:4]) == 1
}

func mod97(s string) int {
	var num strings.Builder
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
			num.WriteRune(c)
		case c >= 'A' && c <= 'Z':
			num.WriteString(strconv.Itoa(int(c-'A') + 10))
		default:
			return -1
		}
	}
	n, _ := new(big.Int).SetString(num.String(), 10)
	return int(new(big.Int).Mod(n, big.NewInt(97)).Int64())
}
