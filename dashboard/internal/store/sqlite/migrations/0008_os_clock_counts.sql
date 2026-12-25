-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- Clock changes become a daily count on the usage report, like help
-- alerts: the dashboard no longer holds the minute each one happened
-- (compliance/DATA-MAP.md C14). The old events and their times are
-- deleted.

ALTER TABLE os_usage ADD COLUMN clock_changes INTEGER NOT NULL DEFAULT 0 CHECK (clock_changes BETWEEN 0 AND 20);

DROP TABLE os_events;
