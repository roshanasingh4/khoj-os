-- Copyright (c) 2026 The Khoj Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style license that can be
-- found in the LICENSE file.
--
-- A day's maths practice totals from the usage report (docs/contracts.md,
-- "practice"): whole minutes and skills newly learnt, summed over everyone
-- on the computer. NULL when the computer did not report practice.

ALTER TABLE os_usage ADD COLUMN practice_minutes INTEGER CHECK (practice_minutes BETWEEN 0 AND 1440);
ALTER TABLE os_usage ADD COLUMN practice_skills INTEGER CHECK (practice_skills BETWEEN 0 AND 500);
