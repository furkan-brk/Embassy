"""SUS puanını ve işlem ortalamasını hesaplar: python puanla.py sonuclar/anket.csv"""
import csv
import statistics as st
import sys


def sus(answers):
    if len(answers) != 10 or any(a not in (1, 2, 3, 4, 5) for a in answers):
        raise ValueError("10 yanıt, her biri 1-5 olmalı")
    # Tek sorular olumlu (yanıt - 1), çift sorular olumsuz (5 - yanıt).
    return 2.5 * sum(a - 1 if i % 2 == 0 else 5 - a for i, a in enumerate(answers))


def main(path):
    with open(path, encoding="utf-8-sig", newline="") as f:
        rows = [r for r in csv.DictReader(f) if (r["katilimci"] or "").strip()]
    if not rows:
        sys.exit("Dosyada katılımcı yok.")
    scores, actions, right, decisions = [], [], 0, 0
    for r in rows:
        s = sus([int(r[f"s{i}"]) for i in range(1, 11)])
        scores.append(s)
        for task in ("onay", "ret"):
            decisions += 1
            right += r[f"{task}_dogru"].strip().lower() in ("e", "evet", "1")
            actions.append(int(r[f"{task}_islem"]))
        print(f'{r["katilimci"]}: SUS {s:.1f}, işlem {r["onay_islem"]} / {r["ret_islem"]}, süre {r["onay_sn"]} / {r["ret_sn"]} sn, yardım {r["yardim"]}')
    print(f"\nKatılımcı: {len(rows)}" + (" (hedef en az 5)" if len(rows) < 5 else ""))
    print(f"SUS ortalaması: {st.mean(scores):.1f} (hedef en az 70)" + (f", standart sapma {st.stdev(scores):.1f}" if len(scores) > 1 else ""))
    print(f"Karar başına işlem: en çok {max(actions)}, ortalama {st.mean(actions):.1f} (hedef en çok 3)")
    print(f"Doğru karar: {right} / {decisions}")
    enough = len(rows) >= 5
    print("SC-10: " + ("TUTTU" if enough and st.mean(scores) >= 70 and max(actions) <= 3 else "TUTMADI" if enough else "henüz karar verilemez"))


if __name__ == "__main__":
    assert sus([5, 1] * 5) == 100 and sus([3] * 10) == 50 and sus([1, 5] * 5) == 0
    main(sys.argv[1])
