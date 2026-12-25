// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import "strings"

// categories maps app ids (Khoj's own apps and Flatpak ids) to the
// category their minutes are counted under. Only the category is kept.
var categories = map[string]string{
	"khoj-books":   "books",
	"khoj-tutor":   "tutor",
	"khoj-ask":     "tutor",
	"khoj-wiki":    "reference",
	"khoj-coding":  "coding",
	"khoj-browser": "web",
	"khoj-web":     "web",

	"org.kde.gcompris":              "learning",
	"org.kde.kalzium":               "learning",
	"org.kde.marble":                "learning",
	"org.kde.kturtle":               "coding",
	"org.kde.kgeography":            "learning",
	"org.kde.ktouch":                "learning",
	"org.geogebra.GeoGebra":         "learning",
	"org.stellarium.Stellarium":     "learning",
	"edu.mit.Scratch":               "coding",
	"org.scratch.Scratch":           "coding",
	"org.thonny.Thonny":             "coding",
	"cc.arduino.IDE2":               "coding",
	"org.libreoffice.LibreOffice":   "office",
	"org.onlyoffice.desktopeditors": "office",
	"org.gnome.TextEditor":          "office",
	"org.tuxpaint.Tuxpaint":         "creative",
	"org.kde.krita":                 "creative",
	"org.gimp.GIMP":                 "creative",
	"org.inkscape.Inkscape":         "creative",
	"org.audacityteam.Audacity":     "creative",
	"org.kde.kdenlive":              "creative",
}

// Category returns the category for an app id.
func Category(app string) string {
	if c, ok := categories[app]; ok {
		return c
	}
	if strings.HasPrefix(app, "org.libreoffice.") {
		return "office"
	}
	return "other"
}
