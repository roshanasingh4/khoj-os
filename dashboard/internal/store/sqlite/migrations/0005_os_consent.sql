-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- The guardian's consent for a Khoj OS computer (compliance/CONSENT.md):
-- who approved the link, when, and which notice they agreed to. This
-- record is the consent artefact. It is deleted with the computer.

ALTER TABLE os_devices ADD COLUMN consent_by TEXT NOT NULL DEFAULT '';
ALTER TABLE os_devices ADD COLUMN consent_at INTEGER;
ALTER TABLE os_devices ADD COLUMN consent_notice TEXT NOT NULL DEFAULT '';
