// Node A şablon yükleyici. Panelde Officer olarak oturum açtıktan sonra
// aynı sekmede tarayıcı konsoluna (F12 → Console) yapıştırın. Oturum anahtarı sekmeden okunur, dışarı gönderilmez.
(async () => {
  const key = Object.keys(sessionStorage).find(k => k.startsWith('embassy.node.v1.') && k.endsWith('.session'));
  const token = key && JSON.parse(sessionStorage.getItem(key)).token;
  if (!token) { console.error('Oturum bulunamadı: önce panelde giriş yapın.'); return; }
  const templates = [
  {
    "templateId": "stok-yenileme",
    "name": "Haftalık stok yenileme raporu",
    "purpose": "Depo stoğuna göre mağazalara önerilen sevkiyatlar",
    "format": "json",
    "maxBytes": 65536,
    "schema": {
      "$schema": "https://json-schema.org/draft/2020-12/schema",
      "type": "object",
      "additionalProperties": false,
      "required": [
        "rapor_tarihi",
        "kalemler",
        "ozet"
      ],
      "properties": {
        "rapor_tarihi": {
          "type": "string",
          "description": "YYYY-AA-GG"
        },
        "kalemler": {
          "type": "array",
          "maxItems": 20,
          "items": {
            "type": "object",
            "additionalProperties": false,
            "required": [
              "sku",
              "depo",
              "depo_stogu",
              "onerilen_sevkiyat",
              "tahmini_teslim"
            ],
            "properties": {
              "sku": {
                "type": "string"
              },
              "depo": {
                "type": "string"
              },
              "depo_stogu": {
                "type": "integer",
                "minimum": 0
              },
              "onerilen_sevkiyat": {
                "type": "integer",
                "minimum": 0
              },
              "tahmini_teslim": {
                "type": "string"
              }
            }
          }
        },
        "ozet": {
          "type": "string",
          "maxLength": 600
        }
      }
    },
    "example": {
      "rapor_tarihi": "2026-12-18",
      "kalemler": [
        {
          "sku": "SKU-101",
          "depo": "TUZLA-01",
          "depo_stogu": 420,
          "onerilen_sevkiyat": 60,
          "tahmini_teslim": "2026-12-20"
        }
      ],
      "ozet": "Süt için Kadıköy ve Çankaya'ya sevkiyat önerilir."
    }
  },
  {
    "templateId": "sevkiyat-durumu",
    "name": "Sevkiyat durum raporu",
    "purpose": "Bölge bazında sevkiyat sayısı, zamanında teslim oranı ve gecikenler",
    "format": "json",
    "maxBytes": 65536,
    "schema": {
      "$schema": "https://json-schema.org/draft/2020-12/schema",
      "type": "object",
      "additionalProperties": false,
      "required": [
        "bolge",
        "toplam_sevkiyat",
        "zamaninda_oran",
        "gecikenler"
      ],
      "properties": {
        "bolge": {
          "type": "string"
        },
        "toplam_sevkiyat": {
          "type": "integer",
          "minimum": 0
        },
        "zamaninda_oran": {
          "type": "number",
          "minimum": 0,
          "maximum": 1
        },
        "gecikenler": {
          "type": "array",
          "maxItems": 10,
          "items": {
            "type": "string"
          }
        }
      }
    },
    "example": {
      "bolge": "Marmara",
      "toplam_sevkiyat": 42,
      "zamaninda_oran": 0.88,
      "gecikenler": [
        "SHP-0007",
        "SHP-0019"
      ]
    }
  },
  {
    "templateId": "magaza-stok-ozeti",
    "name": "Mağaza stok özeti",
    "purpose": "Mağaza bazında kritik SKU'lar ve haftalık satış",
    "format": "json",
    "maxBytes": 65536,
    "schema": {
      "$schema": "https://json-schema.org/draft/2020-12/schema",
      "type": "object",
      "additionalProperties": false,
      "required": [
        "rapor_tarihi",
        "magazalar",
        "ozet"
      ],
      "properties": {
        "rapor_tarihi": {
          "type": "string",
          "description": "YYYY-AA-GG"
        },
        "magazalar": {
          "type": "array",
          "maxItems": 10,
          "items": {
            "type": "object",
            "additionalProperties": false,
            "required": [
              "magaza",
              "kritik_sku_sayisi",
              "kritik_skular",
              "haftalik_satis"
            ],
            "properties": {
              "magaza": {
                "type": "string"
              },
              "kritik_sku_sayisi": {
                "type": "integer",
                "minimum": 0
              },
              "kritik_skular": {
                "type": "array",
                "maxItems": 10,
                "items": {
                  "type": "string"
                }
              },
              "haftalik_satis": {
                "type": "integer",
                "minimum": 0
              }
            }
          }
        },
        "ozet": {
          "type": "string",
          "maxLength": 600
        }
      }
    },
    "example": {
      "rapor_tarihi": "2026-12-18",
      "magazalar": [
        {
          "magaza": "Kadıköy",
          "kritik_sku_sayisi": 2,
          "kritik_skular": [
            "SKU-101",
            "SKU-204"
          ],
          "haftalik_satis": 1340
        },
        {
          "magaza": "Çankaya",
          "kritik_sku_sayisi": 2,
          "kritik_skular": [
            "SKU-101",
            "SKU-204"
          ],
          "haftalik_satis": 1185
        }
      ],
      "ozet": "Süt ve ayçiçek yağı Kadıköy ve Çankaya'da yeniden sipariş seviyesinin altında."
    }
  }
];
  for (const t of templates) {
    const r = await fetch('/api/v1/templates', { method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token, 'Accept-Language': 'tr' },
      body: JSON.stringify(t) });
    const body = await r.json().catch(() => ({}));
    console.log(t.templateId, r.status, r.ok ? 'tamam' : (body.code + ' ' + (body.message || '') + ' ' + (body.detail || '')));
  }
})();
