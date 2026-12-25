-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- When the computer last finished an update check (status.json's
-- checked_at, docs/contracts.md "Update status on the dashboard"); 0 if
-- it did not say.

ALTER TABLE os_update_status ADD COLUMN checked_at INTEGER NOT NULL DEFAULT 0;
