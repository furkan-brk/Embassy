CREATE TABLE embassy_manual_disputes (
  agreement_id TEXT NOT NULL,
  report_id TEXT NOT NULL,
  requester TEXT NOT NULL,
  officer TEXT NOT NULL,
  reason_hash TEXT NOT NULL,
  tx_hash TEXT NOT NULL,
  PRIMARY KEY (agreement_id, report_id)
);
