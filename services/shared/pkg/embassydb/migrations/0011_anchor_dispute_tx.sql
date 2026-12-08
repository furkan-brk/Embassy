-- The ReportDisputed tx, so a node that lost its task row can still record
-- the dispute from the projection (SettlePending, F-DLV-07).
ALTER TABLE embassy_chain_anchors ADD COLUMN dispute_tx TEXT NOT NULL DEFAULT '';
