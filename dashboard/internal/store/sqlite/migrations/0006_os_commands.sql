-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- Khoj OS instant commands (lock, unlock, add time, pause and resume the
-- internet), what each computer last said about itself, and minutes per
-- app per day. Per-app usage is whole minutes per app id, nothing else.

CREATE TABLE os_commands (
  id           TEXT PRIMARY KEY,
  device_id    TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  created_by   INTEGER NOT NULL,
  request_id   TEXT NOT NULL DEFAULT '',
  type         TEXT NOT NULL CHECK (type IN ('lock', 'unlock', 'add_time', 'pause_internet', 'resume_internet')),
  minutes      INTEGER NOT NULL DEFAULT 0,
  issued_at    INTEGER NOT NULL,
  expires_at   INTEGER NOT NULL,
  delivered_at INTEGER,
  acked_at     INTEGER,
  result       TEXT NOT NULL DEFAULT '' CHECK (result IN ('', 'done', 'failed', 'expired')),
  error        TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX os_commands_device ON os_commands(device_id, issued_at);
CREATE UNIQUE INDEX os_commands_request ON os_commands(device_id, created_by, request_id) WHERE request_id <> '';

CREATE TABLE os_remote_state (
  device_id       TEXT PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
  locked          INTEGER NOT NULL DEFAULT 0,
  internet_paused INTEGER NOT NULL DEFAULT 0,
  state_at        INTEGER NOT NULL
) STRICT;

CREATE TABLE os_app_usage (
  device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  date      TEXT NOT NULL,
  app       TEXT NOT NULL,
  minutes   INTEGER NOT NULL CHECK (minutes BETWEEN 0 AND 1440),
  PRIMARY KEY (device_id, date, app)
) STRICT, WITHOUT ROWID;
CREATE INDEX os_app_usage_date ON os_app_usage(date);
