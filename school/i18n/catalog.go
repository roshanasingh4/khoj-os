// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package catalog embeds the school dashboard's message catalogs, one
// <locale>.json per language (docs/i18n.md). Translators edit the JSON;
// this file only makes it part of the binary.
package catalog

import "embed"

// FS holds en.json, hi.json and the other six languages' catalogs.
//
//go:embed *.json
var FS embed.FS
