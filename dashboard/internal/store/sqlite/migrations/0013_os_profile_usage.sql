-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- Each family profile's minutes per day on a computer (docs/contracts.md,
-- "Family profiles": the usage report's profiles). Totals only: the
-- profile's id, its name and kind as the computer has them, and minutes.

CREATE TABLE os_profile_usage (
  device_id  TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  date       TEXT NOT NULL,
  profile_id TEXT NOT NULL CHECK (length(profile_id) BETWEEN 1 AND 64),
  name       TEXT NOT NULL DEFAULT '' CHECK (length(name) <= 64),
  kind       TEXT NOT NULL CHECK (kind IN ('student', 'parent')),
  minutes    INTEGER NOT NULL CHECK (minutes BETWEEN 0 AND 1440),
  PRIMARY KEY (device_id, date, profile_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX os_profile_usage_date ON os_profile_usage(date);
