-- F-CHN-04/05 — OfficerSet → embassy_officers_and_roles (EPIC 2 §4.6).
--
-- The finalized projection writes officers of THIS node into the local role
-- table: chain_synced marks rows the chain owns, chain_active is the last
-- finalized OfficerSet(enabled). A disabled officer keeps its row because
-- embassy_approvals references it; RBAC reads the role from the chain, the
-- local row is its mirror. Admin and auditor rows stay local (chain_synced
-- FALSE) and are never overwritten by an OfficerSet event.

ALTER TABLE embassy_officers_and_roles ADD COLUMN chain_synced BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE embassy_officers_and_roles ADD COLUMN chain_active BOOLEAN NOT NULL DEFAULT FALSE;
