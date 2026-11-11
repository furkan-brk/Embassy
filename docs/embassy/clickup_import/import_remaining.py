#!/usr/bin/env python3
"""
Embassy ClickUp içe aktarma — kalan alt görevler.

ClickUp MCP günlük limiti (100 çağrı) dolduğu için kalan görevleri ClickUp REST API v2
ile oluşturur. Yalnızca Python 3.8+ standart kütüphanesini kullanır.

Kullanım (Windows PowerShell):
    $env:CLICKUP_TOKEN = "pk_..."          # ClickUp > Settings > Apps > API Token
    python docs\\embassy\\clickup_import\\import_remaining.py            # önce kuru deneme
    python docs\\embassy\\clickup_import\\import_remaining.py --apply    # gerçekten oluştur

- Token dosyaya yazılmaz, sadece ortam değişkeninden okunur.
- Başarılı her görev `created.json` dosyasına yazılır; script tekrar çalıştırılırsa
  zaten oluşturulmuş görevleri atlar (çift kayıt oluşmaz).
- Açıklamalar `markdown_content` alanıyla gönderilir (tablolar ve kod blokları korunur).
"""
import json, os, sys, time, urllib.request, urllib.error
from datetime import datetime, timezone, timedelta

HERE = os.path.dirname(os.path.abspath(__file__))
DATA = os.path.join(HERE, "remaining.json")
DONE = os.path.join(HERE, "created.json")
API = "https://api.clickup.com/api/v2"
PRIO = {"urgent": 1, "high": 2, "normal": 3, "low": 4}
IST = timezone(timedelta(hours=3))


def ms(day):  # 'YYYY-MM-DD' -> öğlen 12:00 İstanbul, epoch ms
    y, m, d = map(int, day.split("-"))
    return int(datetime(y, m, d, 12, 0, tzinfo=IST).timestamp() * 1000)


def post(token, path, body):
    req = urllib.request.Request(API + path, data=json.dumps(body).encode("utf-8"), method="POST",
                                 headers={"Authorization": token, "Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=30) as r:
        return json.loads(r.read().decode("utf-8"))


def main():
    apply = "--apply" in sys.argv
    data = json.load(open(DATA, encoding="utf-8"))
    done = json.load(open(DONE, encoding="utf-8")) if os.path.exists(DONE) else {}
    todo = [t for t in data["tasks"] if t["code"] not in done]
    print(f"Toplam {len(data['tasks'])}, zaten oluşturulmuş {len(done)}, oluşturulacak {len(todo)}")
    if not apply:
        for t in todo:
            print(f"  [kuru deneme] {t['name']}  (parent={t['parent']}, {t['start']}→{t['due']})")
        print("\nGerçekten oluşturmak için --apply ile çalıştırın.")
        return
    token = os.environ.get("CLICKUP_TOKEN", "").strip()
    if not token:
        sys.exit("CLICKUP_TOKEN ortam değişkeni boş.")
    for i, t in enumerate(todo, 1):
        body = {
            "name": t["name"],
            "markdown_content": t["markdown"],
            "parent": t["parent"],
            "priority": PRIO[t["priority"]],
            "start_date": ms(t["start"]), "start_date_time": False,
            "due_date": ms(t["due"]), "due_date_time": False,
            "tags": t["tags"],
        }
        if t["assign"]:
            body["assignees"] = [data["furkan_id"]]
        for attempt in range(3):
            try:
                res = post(token, f"/list/{data['list_id']}/task", body)
                done[t["code"]] = res["id"]
                json.dump(done, open(DONE, "w", encoding="utf-8"), indent=1)
                print(f"[{i}/{len(todo)}] ✓ {t['name']} → {res['id']}")
                break
            except urllib.error.HTTPError as e:
                msg = e.read().decode("utf-8", "replace")
                if e.code == 429 and attempt < 2:
                    print("  hız sınırı, 60 sn bekleniyor..."); time.sleep(60); continue
                sys.exit(f"[{i}] ✗ {t['name']}: HTTP {e.code} {msg}")
        time.sleep(0.8)
    print(f"\nTamamlandı. {len(done)} görev created.json'da.")


if __name__ == "__main__":
    main()
