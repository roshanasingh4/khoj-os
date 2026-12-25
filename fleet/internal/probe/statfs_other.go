// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !linux

package probe

func statfs(string) (total, free, dev uint64, ok bool) { return 0, 0, 0, false }
