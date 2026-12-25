-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- The reading coach's totals from the usage report (docs/contracts.md,
-- "reading"): sessions, minutes and words read, per day for the whole
-- computer and per family profile. Never speed or accuracy (compliance C15).
-- NULL when the report did not carry them.

ALTER TABLE os_usage ADD COLUMN reading_sessions INTEGER CHECK (reading_sessions BETWEEN 1 AND 500);
ALTER TABLE os_usage ADD COLUMN reading_minutes INTEGER CHECK (reading_minutes BETWEEN 0 AND 1440);
ALTER TABLE os_usage ADD COLUMN reading_words INTEGER CHECK (reading_words BETWEEN 0 AND 200000);
ALTER TABLE os_profile_usage ADD COLUMN reading_sessions INTEGER CHECK (reading_sessions BETWEEN 1 AND 500);
ALTER TABLE os_profile_usage ADD COLUMN reading_minutes INTEGER CHECK (reading_minutes BETWEEN 0 AND 1440);
ALTER TABLE os_profile_usage ADD COLUMN reading_words INTEGER CHECK (reading_words BETWEEN 0 AND 200000);
