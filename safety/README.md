# Khoj OS safety

The child online-safety shield. It works offline and sends no browsing data anywhere. The contract with the other
components is in [docs/contracts.md](../docs/contracts.md), section "Child online safety".

| Part | What it does |
|---|---|
| `lists/`, `blocklist/`, `cmd/khoj-safety-build/` | DNS blocklists for gambling and betting, adult content, malware and phishing, built from pinned, openly licensed lists ([LICENSES.md](LICENSES.md)). `blocklist/` is the Go reader that khoj-policyd can use. |
| `extension/` | Khoj Safety, a browser extension force-installed by Chromium policy. Its detector warns before a page takes a UPI PIN, an OTP, card or bank details or an Aadhaar number, and it opens the blocked screen when the DNS filter blocks a site. |
| `www/` | The safety screens, served by khoj-web at `/safety/`: the warning, the blocked site screen, "Is this site real?", help with the helplines, and the calm screen after "Something made me uncomfortable". English and Hindi, built on `web/www/shared/`. |
| `crx/` | Packs and signs the extension as CRX3. |

## How it fits together

```
page asks for a UPI PIN ──> extension (detector, on this computer) ──> /safety/warn/#k=upi_pin&h=<host>&t=<token>
blocked name ──> policyd DNS filter: NXDOMAIN ──> extension sees ERR_NAME_NOT_RESOLVED ──> /safety/blocked/#h=<host>
                                                         └─> GET /api/policyd/v1/safety/lookup?host= (on this computer)
warning shown, site blocked, help asked ──> POST /api/policyd/v1/safety/event {"kind"} ──> daily counts to the dashboard
```

The screens get their details after `#`, which never reaches a server. Only counts leave the computer: `safety_events`
and `safety_alerts` per day in the usage report, never a site or address.

## The detector

`extension/detector.js` looks at the visible form fields of a page. A field counts only when the words that describe it
(label, name, placeholder, `autocomplete`, ARIA label, or the short text right next to it) say what it asks for, so an
article about OTP scams or a PIN-code (postal) field does not warn. Rows of one-character boxes next to "OTP" count too.
On gov.in, nic.in and the sites in `www/data/official.json`, only a UPI PIN request warns: a UPI PIN is never typed into
a web page. Words such as "scholarship", "prize", "refund" and "KYC" on the page add a line about being rushed.
Fixtures for the tests are in `tests/fixtures/positive/` and `tests/fixtures/negative/`; each says what it expects in
`<meta name="khoj-expect">`.

## "Is this site real?"

`www/official-check.js` classifies a host as official (gov.in, nic.in, or a listed body such as the National Testing
Agency or CISCE), a school or college site (ac.in, edu.in), a lookalike (copies a name like "scholarship", "nsp", "gov"
or "cbse" without being official), or unknown. To add a site, take its address from the body's own gov.in or nic.in page.

## Build and image

- `ci-prebuild.sh` builds `bin/khoj-safety-build`, the lists into `dist/blocklists/` (sizes and spot checks included),
  and the signed extension into `dist/extension/`. `KHOJ_STRICT=1` makes a failed download fatal. Set the repository
  secret `KHOJ_SAFETY_EXTENSION_KEY` (a PEM RSA key) to keep the extension id the same between builds.
- `install-into-rootfs.sh` copies the screens to `/usr/share/khoj-os/www/safety/`, the lists to
  `/usr/share/khoj/safety/blocklists/`, the extension to `/usr/share/khoj/extensions/`, the Chromium policy to
  `/usr/share/khoj/safety/` with a tmpfiles.d link into `/etc/khoj/policies/managed/`, and the licences to
  `/usr/share/doc/khoj-safety/`.
- To update a list: change its pinned commit in `lists/sources.json` and empty its `sha256`. The build then fails and
  prints the new hash; check the file and pin it.

Everything is built and tested in GitHub Actions ([safety.yml](../.github/workflows/safety.yml)): Go tests, the
blocklist build and size checks, the detector on the fixtures, the extension end to end in Chromium with the real
khoj-web, screenshots of every screen in English and Hindi, and the packed extension in the released Khoj browser.
