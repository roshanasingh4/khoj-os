// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package collector

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/atomicfile"
	"github.com/roshanasingh4/khoj-os/fleet/internal/join"
)

// District is the server this hub was joined to from its page, kept in
// district.json (mode 0600). It takes the place of SERVER and TOKEN_FILE.
type District struct {
	Server   string    `json:"server"`
	Token    string    `json:"token"`
	School   string    `json:"school"`
	Name     string    `json:"name,omitempty"`
	JoinedAt time.Time `json:"joined_at"`
}

// ErrOtherSchool is a join code made for another school.
var ErrOtherSchool = errors.New("this join code is for another school")

func (c *Collector) districtPath() string { return filepath.Join(c.Dir, "district.json") }

// District returns the server the hub was joined to, if any.
func (c *Collector) District() (District, bool) {
	b, err := os.ReadFile(c.districtPath())
	if err != nil {
		return District{}, false
	}
	var d District
	if json.Unmarshal(b, &d) != nil || d.Server == "" || d.Token == "" {
		return District{}, false
	}
	return d, true
}

// Join keeps a join code's server and token. A hub set up for one school
// refuses another school's code; a hub with no school code takes it.
func (c *Collector) Join(code join.Code) (District, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.School.Code != "" && c.School.Code != code.School {
		return District{}, ErrOtherSchool
	}
	d := District{Server: code.Server, Token: code.Token, School: code.School, Name: code.Name, JoinedAt: c.now()}
	b, _ := json.MarshalIndent(d, "", "  ")
	if err := atomicfile.Write(c.districtPath(), b, 0o600); err != nil {
		return District{}, err
	}
	if c.School.Code == "" {
		c.School.Code = code.School
		if code.Name != "" {
			c.School.Name = code.Name
		}
	}
	return d, nil
}

// Target is where uploads go: the joined server, else the configured one.
func (c *Collector) Target(server, token string) (string, string) {
	if d, ok := c.District(); ok {
		if c.School.Code == "" || c.School.Code == d.School {
			return d.Server, d.Token
		}
	}
	return server, token
}
