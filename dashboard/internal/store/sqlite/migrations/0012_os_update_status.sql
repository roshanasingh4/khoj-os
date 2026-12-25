-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- The computer's last OS update report (docs/contracts.md, "Update status
-- on the dashboard"): its version and update state, nothing else.

CREATE TABLE os_update_status (
  device_id      TEXT PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
  channel        TEXT NOT NULL CHECK (channel IN ('canary', 'beta', 'stable')),
  version        TEXT NOT NULL DEFAULT '' CHECK (length(version) <= 64),
  commit_id      TEXT NOT NULL DEFAULT '' CHECK (length(commit_id) <= 128),
  state          TEXT NOT NULL CHECK (length(state) <= 20),
  staged_version TEXT NOT NULL DEFAULT '' CHECK (length(staged_version) <= 64),
  updated_at     INTEGER NOT NULL,
  received_at    INTEGER NOT NULL
) STRICT;
