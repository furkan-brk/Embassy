#!/usr/bin/env bash
# Sunum için: bir düğümün denetim günlüğünde tek kaydı bozar, sonra geri alır.
# Paneldeki "Bütünlüğü doğrula" bozuk kaydı göstermelidir.
#
#   dev/embassy/demo-audit-tamper.sh break   <postgres-konteyneri> <veritabanı> [kayıt no]
#   dev/embassy/demo-audit-tamper.sh restore <postgres-konteyneri> <veritabanı>
#
# Yalnız kendi demo düğümünüzde kullanın. Eski değer aynı veritabanındaki
# embassy_demo_tamper tablosunda durur; `restore` onu geri yazıp tabloyu siler.
# Bozukken düğüm günlüğü zincire yazmaz, bu yüzden sunumdan sonra `restore` şart.
# Kullanıcı adı postgres değilse PGUSER ile verin.
set -euo pipefail

usage() { sed -n '2,12p' "$0"; exit 2; }
[ $# -ge 3 ] || usage
action=$1 container=$2 db=$3 idx=${4:-}
[[ $idx =~ ^[0-9]*$ ]] || usage

sql() {
  docker exec -i "$container" psql -qAt -v ON_ERROR_STOP=1 \
    -U "${PGUSER:-postgres}" -d "$db"
}

case $action in
  break)
    # Kayıt verilmezse sondan üçüncüsü: ilk sayfada olmayabilir, "Bozuk kayda
    # git" düğmesi onu bulur.
    sql <<SQL
BEGIN;
CREATE TABLE embassy_demo_tamper AS
  SELECT idx, actor FROM embassy_audit_entries
  WHERE idx = COALESCE(NULLIF('$idx', '')::bigint,
                       (SELECT GREATEST(max(idx) - 2, 1) FROM embassy_audit_entries));
DO \$\$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM embassy_demo_tamper) THEN
    RAISE EXCEPTION 'kayit bulunamadi';
  END IF;
END \$\$;
ALTER TABLE embassy_audit_entries DISABLE TRIGGER embassy_audit_entries_append_only;
UPDATE embassy_audit_entries e SET actor = '0x000000000000000000000000000000000000dead'
  FROM embassy_demo_tamper t WHERE e.idx = t.idx;
ALTER TABLE embassy_audit_entries ENABLE TRIGGER embassy_audit_entries_append_only;
COMMIT;
SELECT 'Bozulan kayıt: #' || idx FROM embassy_demo_tamper;
SQL
    ;;
  restore)
    sql <<'SQL'
BEGIN;
ALTER TABLE embassy_audit_entries DISABLE TRIGGER embassy_audit_entries_append_only;
UPDATE embassy_audit_entries e SET actor = t.actor
  FROM embassy_demo_tamper t WHERE e.idx = t.idx;
ALTER TABLE embassy_audit_entries ENABLE TRIGGER embassy_audit_entries_append_only;
SELECT 'Geri alınan kayıt: #' || idx FROM embassy_demo_tamper;
DROP TABLE embassy_demo_tamper;
COMMIT;
SQL
    ;;
  *) usage ;;
esac
