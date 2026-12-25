-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- A lock command can warn the child first: the computer counts down
-- warning_seconds ("save your work") before it locks. 0 locks at once.

ALTER TABLE os_commands ADD COLUMN warning_seconds INTEGER NOT NULL DEFAULT 0 CHECK (warning_seconds BETWEEN 0 AND 300);
