// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package state

// MaxPracticeDays is how many days of practice totals are kept.
const MaxPracticeDays = 31

// PracticeDay is one day of maths practice: whole minutes and skills
// mastered, totals only.
type PracticeDay struct {
	Minutes        int `json:"minutes"`
	SkillsMastered int `json:"skills_mastered"`
}
