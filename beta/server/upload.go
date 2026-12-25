package main

import (
	"html/template"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/beta/report"
)

// The upload page is for a teacher or volunteer with saved report files from USB sticks. Plain HTML: it works on any
// browser, with no script and nothing loaded from elsewhere.
var uploadTmpl = template.Must(template.New("upload").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Upload Khoj OS feedback · फ़ीडबैक भेजें</title>
<style>
:root{--bg:#EDF1F7;--surface:#fff;--ink:#141820;--ink2:#465063;--line:#D5DBE5;--primary:#1446A0;--ok:#0B7A4B;--danger:#C4314B;--needle:#0D9488}
@media (prefers-color-scheme:dark){:root{--bg:#131826;--surface:#1E2433;--ink:#EEF1F6;--ink2:#B5BDCB;--line:#343C4F;--primary:#8DB2FF;--ok:#6FD3A0;--danger:#FF8A9B}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);font:15px/1.6 "Noto Sans","Noto Sans Devanagari",system-ui,sans-serif}
main{max-width:40rem;margin:0 auto;padding:2.5rem 1.25rem}h1{font-size:1.75rem;line-height:1.25;margin:0 0 .5rem;font-weight:600}
p{margin:.5rem 0;color:var(--ink2)}.hi{font-size:16px}form{margin-top:1.5rem;background:var(--surface);border-radius:8px;padding:1.5rem;box-shadow:inset 0 0 0 1px var(--line)}
label{display:block;font-weight:600;margin-bottom:.5rem}input[type=file]{display:block;width:100%;padding:.75rem;border:1px dashed var(--ink2);border-radius:6px;background:var(--bg);color:var(--ink)}
button{margin-top:1rem;min-height:2.5rem;padding:0 1.25rem;border:0;border-radius:6px;background:var(--primary);color:var(--surface);font:inherit;font-weight:600;cursor:pointer}
button:focus-visible,input:focus-visible{outline:2px solid var(--primary);outline-offset:2px}
ul{list-style:none;padding:0;margin:1.5rem 0 0}li{background:var(--surface);border-radius:8px;padding:.75rem 1rem;margin-top:.5rem;box-shadow:inset 3px 0 0 var(--needle),inset 0 0 0 1px var(--line)}
li.bad{box-shadow:inset 0 0 0 2px var(--danger)}li.bad .name::after{content:" · not sent · नहीं भेजी गई";color:var(--danger)}.name{font-weight:600;word-break:break-all}
</style></head><body><main>
<h1>Upload feedback from Khoj OS computers</h1>
<p>Choose the report files that Send feedback saved on a USB stick. Their names start with <code>khoj-feedback-</code>.
Each one becomes a report for the Khoj OS team. A file sent twice counts once.</p>
<p class="hi" lang="hi">USB स्टिक पर सेव की गई फ़ीडबैक फ़ाइलें चुनें (नाम <code>khoj-feedback-</code> से शुरू होते हैं)। हर फ़ाइल Khoj OS टीम तक एक रिपोर्ट बनकर पहुँचेगी। एक ही फ़ाइल दो बार भेजने पर भी वह एक ही बार गिनी जाएगी।</p>
<form method="post" action="/upload" enctype="multipart/form-data">
<label for="f">Report files · रिपोर्ट फ़ाइलें</label>
<input id="f" type="file" name="file" accept=".json,application/json" multiple required>
<button type="submit">Upload · भेजें</button>
</form>
{{if .}}<ul>{{range .}}<li{{if not .OK}} class="bad"{{end}}><span class="name">{{.Name}}</span><br>{{.Text}}</li>{{end}}</ul>{{end}}
</main></body></html>
`))

type uploadResult struct {
	Name string
	OK   bool
	Text string
}

func (r *Receiver) uploadPage(w http.ResponseWriter, _ *http.Request, results []uploadResult) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = uploadTmpl.Execute(w, results)
}

var uploadErrText = map[string]string{
	"bad_file":     "This is not a Khoj OS feedback file. · यह Khoj OS फ़ीडबैक फ़ाइल नहीं है।",
	"bad_checksum": "This file was changed after it was saved, so it was not sent. · सेव होने के बाद यह फ़ाइल बदली गई, इसलिए नहीं भेजी गई।",
	"rate_limited": "Too many reports right now. Try again in an hour. · अभी बहुत सारी रिपोर्ट आ गई हैं। एक घंटे बाद फिर कोशिश करें।",
	"too_large":    "This file is too big. · यह फ़ाइल बहुत बड़ी है।",
}

func (r *Receiver) upload(w http.ResponseWriter, req *http.Request) {
	if !r.limit.allow("up:"+r.clientKey(req), 20, time.Hour) {
		w.WriteHeader(http.StatusTooManyRequests)
		r.uploadPage(w, req, []uploadResult{{Name: "", Text: uploadErrText["rate_limited"]}})
		return
	}
	req.Body = http.MaxBytesReader(w, req.Body, 60<<20)
	mr, err := req.MultipartReader()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		r.uploadPage(w, req, []uploadResult{{Text: uploadErrText["bad_file"]}})
		return
	}
	var results []uploadResult
	for n := 0; n < 20; n++ {
		part, err := mr.NextPart()
		if err != nil {
			break
		}
		if part.FormName() != "file" {
			continue
		}
		name := part.FileName()
		if len(name) > 80 {
			name = name[:80]
		}
		b, err := io.ReadAll(io.LimitReader(part, report.MaxPayload+64<<10+1))
		res := uploadResult{Name: name}
		switch {
		case err != nil || len(b) > report.MaxPayload+64<<10:
			res.Text = uploadErrText["too_large"]
		default:
			payload, err := report.ReadFile(b)
			if err != nil {
				res.Text = uploadErrText[report.Code(err)]
				break
			}
			status, out := r.file(req.Context(), payload, "usb")
			switch {
			case status == 200 || status == 201:
				res.OK = true
				num, _ := out["issue"].(int)
				res.Text = "Sent: report " + strconv.Itoa(num) + ". Thank you. · भेज दी गई: रिपोर्ट " + strconv.Itoa(num) + "। धन्यवाद।"
				if d, _ := out["duplicate"].(bool); d {
					res.Text = "Already sent before: report " + strconv.Itoa(num) + ". · पहले ही भेजी जा चुकी है: रिपोर्ट " + strconv.Itoa(num) + "।"
				}
			default:
				code, _ := out["error"].(string)
				if t, ok := uploadErrText[code]; ok {
					res.Text = t
				} else {
					res.Text = "Not sent (" + strings.ReplaceAll(code, "_", " ") + "). Try again later. · नहीं भेजी जा सकी। बाद में फिर कोशिश करें।"
				}
			}
		}
		results = append(results, res)
	}
	if len(results) == 0 {
		results = []uploadResult{{Text: uploadErrText["bad_file"]}}
	}
	r.uploadPage(w, req, results)
}
