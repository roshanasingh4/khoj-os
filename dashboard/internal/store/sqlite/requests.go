// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sqlite

import "database/sql"

// SQL is the open database, for the Requests system (requests/), which
// keeps its own tables (khoj_request*) in the same file.
func (s *DB) SQL() *sql.DB { return s.db }
