// Generates the demo market's products, stock, sales and orders; same seed,
// same data.

package main

// Deterministic synthetic data for NovaRetail, the store chain on Embassy
// node A. Everything is fake. The SKUs match the Kuzey Logistics WMS
// (dev/embassy/wms-sim) so a replenishment job from node A to node B lines up:
// the store sees what is running low, the warehouse holds the stock.

type Product struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Unit     string `json:"unit"`
}

type StoreStock struct {
	Store        string `json:"store"`
	SKU          string `json:"sku"`
	OnHand       int    `json:"on_hand"`
	ReorderAt    int    `json:"reorder_at"`
	BelowReorder bool   `json:"below_reorder"`
}

type DailySales struct {
	Date  string `json:"date"`
	Store string `json:"store"`
	SKU   string `json:"sku"`
	Units int    `json:"units"`
}

type ReplenishmentOrder struct {
	ID        string `json:"order_id"`
	Store     string `json:"store"`
	SKU       string `json:"sku"`
	Quantity  int    `json:"quantity"`
	Status    string `json:"status"`
	Requested string `json:"requested_at"`
	Supplier  string `json:"supplier"`
}

type Dataset struct {
	Products []Product
	Stock    []StoreStock
	Sales    []DailySales
	Orders   []ReplenishmentOrder
}

var (
	products = []Product{
		{"SKU-101", "Süt 1 L (koli 12)", "Kahvaltılık", "koli"},
		{"SKU-204", "Ayçiçek yağı 5 L", "Temel gıda", "bidon"},
		{"SKU-309", "Tam buğday makarna 500 g", "Temel gıda", "paket"},
		{"SKU-400", "Beyaz peynir 600 g", "Kahvaltılık", "paket"},
		{"SKU-401", "Çay 1 kg", "İçecek", "paket"},
		{"SKU-402", "Pirinç 2 kg", "Temel gıda", "paket"},
		{"SKU-403", "Bulaşık deterjanı 1,5 L", "Temizlik", "şişe"},
	}
	stores = []string{"Kadıköy", "Beşiktaş", "Çankaya", "Alsancak"}
)

// Generate builds the dataset. A small LCG keeps it reproducible without
// math/rand's global state; the numbers only need to look plausible.
func Generate(seed int64) *Dataset {
	r := uint64(seed)
	next := func(n int) int {
		r = r*6364136223846793005 + 1442695040888963407
		return int((r >> 33) % uint64(n))
	}
	d := &Dataset{Products: products}
	for _, st := range stores {
		for _, p := range products {
			reorder := 20 + next(30)
			onHand := next(140)
			// The demo story: milk and oil run low in Kadıköy and Çankaya.
			if (p.SKU == "SKU-101" || p.SKU == "SKU-204") && (st == "Kadıköy" || st == "Çankaya") {
				onHand = 3 + next(10)
			}
			d.Stock = append(d.Stock, StoreStock{st, p.SKU, onHand, reorder, onHand < reorder})
		}
	}
	days := []string{"2026-12-12", "2026-12-13", "2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17", "2026-12-18"}
	for _, day := range days {
		for _, st := range stores {
			for _, p := range products {
				u := 4 + next(25)
				if p.SKU == "SKU-101" {
					u += 15
				}
				d.Sales = append(d.Sales, DailySales{day, st, p.SKU, u})
			}
		}
	}
	statuses := []string{"open", "open", "sent_to_supplier", "delivered"}
	n := 1
	for _, s := range d.Stock {
		if !s.BelowReorder {
			continue
		}
		d.Orders = append(d.Orders, ReplenishmentOrder{
			ID: "PO-2026-" + pad(n), Store: s.Store, SKU: s.SKU,
			Quantity: (s.ReorderAt-s.OnHand)*3 + 20, Status: statuses[next(len(statuses))],
			Requested: days[4+next(3)], Supplier: "Kuzey Lojistik",
		})
		n++
	}
	return d
}

func pad(n int) string {
	s := "000" + itoa(n)
	return s[len(s)-4:]
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
