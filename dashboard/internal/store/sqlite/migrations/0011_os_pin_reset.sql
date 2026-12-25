-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- Forgotten PIN on a linked computer (docs/contracts.md, "Forgotten PIN"):
-- the computer's waiting request, and the set_pin command that answers it.
-- The command carries only the PIN's PBKDF2 hash, made in the parent's
-- browser; the hash is cleared once the computer acknowledges it. SQLite
-- cannot change a CHECK, so os_commands is rebuilt with the new type.

CREATE TABLE os_commands_new (
  id              TEXT PRIMARY KEY,
  device_id       TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  created_by      INTEGER NOT NULL,
  request_id      TEXT NOT NULL DEFAULT '',
  type            TEXT NOT NULL CHECK (type IN ('lock', 'unlock', 'add_time', 'pause_internet', 'resume_internet', 'set_pin')),
  minutes         INTEGER NOT NULL DEFAULT 0,
  issued_at       INTEGER NOT NULL,
  expires_at      INTEGER NOT NULL,
  delivered_at    INTEGER,
  acked_at        INTEGER,
  result          TEXT NOT NULL DEFAULT '' CHECK (result IN ('', 'done', 'failed', 'expired')),
  error           TEXT NOT NULL DEFAULT '',
  warning_seconds INTEGER NOT NULL DEFAULT 0 CHECK (warning_seconds BETWEEN 0 AND 300),
  pin_hash        TEXT NOT NULL DEFAULT '' CHECK (length(pin_hash) <= 200),
  requested_at    TEXT NOT NULL DEFAULT '' CHECK (length(requested_at) <= 40)
) STRICT;
INSERT INTO os_commands_new(id, device_id, created_by, request_id, type, minutes, issued_at, expires_at, delivered_at,
  acked_at, result, error, warning_seconds)
  SELECT id, device_id, created_by, request_id, type, minutes, issued_at, expires_at, delivered_at, acked_at, result,
  error, warning_seconds FROM os_commands;
DROP TABLE os_commands;
ALTER TABLE os_commands_new RENAME TO os_commands;
CREATE INDEX os_commands_device ON os_commands(device_id, issued_at);
CREATE UNIQUE INDEX os_commands_request ON os_commands(device_id, created_by, request_id) WHERE request_id <> '';

-- At most one waiting request per computer. requested_at is the computer's
-- own text, echoed back in set_pin; received_at is the dashboard's clock,
-- which the 24 hour expiry counts from (a child can change the computer's).
-- command_id is the newest set_pin sent for it, '' before the parent acts.
CREATE TABLE os_pin_reset (
  device_id    TEXT PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
  requested_at TEXT NOT NULL CHECK (length(requested_at) BETWEEN 1 AND 40),
  received_at  INTEGER NOT NULL,
  command_id   TEXT NOT NULL DEFAULT ''
) STRICT;
