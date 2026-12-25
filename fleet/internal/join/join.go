// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package join is the code that connects a school's hub to a district or
// NGO server: the server shows it once, a teacher pastes it on the hub's
// page. It holds the server's address, the school and its upload token, so
// nobody edits files on the hub.
package join

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

// Prefix starts every join code.
const Prefix = "kfj1."

// Code is what a join code carries.
type Code struct {
	Server string `json:"s"` // http(s)://host[:port][/path], no trailing slash
	School string `json:"c"`
	Name   string `json:"n,omitempty"`
	Token  string `json:"t"`
}

// ErrInvalid is a code that is not a join code, or is damaged.
var ErrInvalid = errors.New("not a valid join code")

// Make returns the join code.
func Make(c Code) string {
	b, _ := json.Marshal(c)
	return Prefix + base64.RawURLEncoding.EncodeToString(b)
}

// Parse reads a join code. Spaces and line breaks (from copying) are ignored.
func Parse(s string) (Code, error) {
	s = strings.Join(strings.Fields(s), "")
	if !strings.HasPrefix(s, Prefix) || len(s) > 2048 {
		return Code{}, ErrInvalid
	}
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(s, Prefix))
	if err != nil {
		return Code{}, ErrInvalid
	}
	var c Code
	if json.Unmarshal(b, &c) != nil {
		return Code{}, ErrInvalid
	}
	c.Server = strings.TrimRight(c.Server, "/")
	u, err := url.Parse(c.Server)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Code{}, ErrInvalid
	}
	if c.School == "" || len(c.School) > 32 || strings.ContainsAny(c.School, "/?#&<>\"' ") || !strings.HasPrefix(c.Token, "kft_") || len(c.Token) > 128 {
		return Code{}, ErrInvalid
	}
	if len(c.Name) > 120 {
		c.Name = c.Name[:120]
	}
	return c, nil
}
