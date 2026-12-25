-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- Help alerts per day (how many times the student pressed "Something made
-- me uncomfortable", a count only) and generic events a computer reports
-- for its guardian (today only clock_changed, with its time and nothing
-- else). Safety warnings are never sent, so nothing here holds them.

ALTER TABLE os_usage ADD COLUMN safety_alerts INTEGER NOT NULL DEFAULT 0 CHECK (safety_alerts BETWEEN 0 AND 100);

CREATE TABLE os_events (
  device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  kind      TEXT NOT NULL CHECK (kind IN ('clock_changed')),
  at        INTEGER NOT NULL,
  PRIMARY KEY (device_id, kind, at)
) STRICT, WITHOUT ROWID;
CREATE INDEX os_events_at ON os_events(at);
