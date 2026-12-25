-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- Guardian notifications (Web Push): one subscription per guardian per
-- browser, each guardian's choices, and once-keys so an event is pushed
-- once. Answer buttons carry Requests' own one-time tokens (requests/). No website,
-- page title or anything a child typed is stored.

CREATE TABLE push_subscriptions (
  id           INTEGER PRIMARY KEY,
  user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  endpoint     TEXT NOT NULL UNIQUE,
  p256dh       BLOB NOT NULL,
  auth         BLOB NOT NULL,
  lang         TEXT NOT NULL DEFAULT 'en' CHECK (lang IN ('en', 'hi')),
  created_at   INTEGER NOT NULL,
  last_used_at INTEGER
) STRICT;
CREATE INDEX push_subscriptions_user ON push_subscriptions(user_id);

CREATE TABLE notify_prefs (
  user_id     INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  off         TEXT NOT NULL DEFAULT '',
  quiet_start INTEGER NOT NULL DEFAULT -1 CHECK (quiet_start BETWEEN -1 AND 1439),
  quiet_end   INTEGER NOT NULL DEFAULT -1 CHECK (quiet_end BETWEEN -1 AND 1439)
) STRICT;

CREATE TABLE notify_once (
  device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  key       TEXT NOT NULL,
  at        INTEGER NOT NULL,
  PRIMARY KEY (device_id, key)
) STRICT, WITHOUT ROWID;
CREATE INDEX notify_once_at ON notify_once(at);
