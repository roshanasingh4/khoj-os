-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- Khoj OS device policies. A linked Khoj OS computer is a row in devices
-- (platform 'khoj-os') plus a row in os_devices with its policy. Claims
-- are the QR-code linking flow; only hashes of their two secrets are kept.
-- Usage is minutes of computer time per day, nothing else. Numbered 0004
-- to follow the browser server's 0003_classroom.sql.

CREATE TABLE device_claims (
  id           INTEGER PRIMARY KEY,
  claim_hash   BLOB NOT NULL UNIQUE,
  link_hash    BLOB NOT NULL UNIQUE,
  os_device_id TEXT NOT NULL,
  device_name  TEXT NOT NULL,
  created_at   INTEGER NOT NULL,
  expires_at   INTEGER NOT NULL,
  state        TEXT NOT NULL DEFAULT 'waiting' CHECK (state IN ('waiting', 'approved', 'denied', 'used')),
  group_id     INTEGER REFERENCES groups(id) ON DELETE CASCADE,
  nickname     TEXT NOT NULL DEFAULT '',
  decided_by   TEXT NOT NULL DEFAULT '',
  decided_at   INTEGER,
  device_id    TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX device_claims_expires ON device_claims(expires_at);

CREATE TABLE os_devices (
  device_id    TEXT PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
  os_device_id TEXT NOT NULL,
  policy       TEXT NOT NULL,
  revision     INTEGER NOT NULL CHECK (revision >= 1),
  updated_by   TEXT NOT NULL,
  updated_at   INTEGER NOT NULL,
  last_seen_at INTEGER
) STRICT;
CREATE INDEX os_devices_os_id ON os_devices(os_device_id);

CREATE TABLE os_usage (
  device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  date      TEXT NOT NULL,
  minutes   INTEGER NOT NULL CHECK (minutes BETWEEN 0 AND 1440),
  PRIMARY KEY (device_id, date)
) STRICT, WITHOUT ROWID;
CREATE INDEX os_usage_date ON os_usage(date);
