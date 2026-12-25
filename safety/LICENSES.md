# Licences of the Khoj OS safety blocklists

The image ships DNS blocklists built from these lists, at the pinned versions in
`safety/lists/sources.json`. `blocklist-sources.json` next to this file records the exact files used (URL and SHA-256)
and how many entries came from each.

| List | Used for | Licence |
|---|---|---|
| [StevenBlack/hosts](https://github.com/StevenBlack/hosts), `alternates/gambling-only` | gambling | MIT. Its gambling sources (bigdargon hostsVN, Sinfonietta) are MIT. |
| [StevenBlack/hosts](https://github.com/StevenBlack/hosts), `alternates/porn-only` | adult | MIT. Its sources bigdargon, clefspeare13 and Sinfonietta are MIT; brijrajparmar27 and tiuxo are [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). |
| [HaGeZi DNS blocklists](https://github.com/hagezi/dns-blocklists): gambling mini, threat intelligence (TIF) mini, fake | gambling, malware, phishing | [GPL-3.0](https://www.gnu.org/licenses/gpl-3.0.html). The lists are redistributed unchanged in content (merged, de-duplicated and sorted); the source is the pinned commit above. |
| Khoj OS curated list (`safety/lists/curated/`) | gambling | MIT, like this repository |

Lists that were considered and left out:

- **The StevenBlack base list** (adware and malware). Some of its sources are non-commercial or carry no licence.
- **OISD.** It is GPL-3.0, but its lists cover adverts and trackers (and a very large adult list), not the categories
  this component blocks.
- **URLhaus (abuse.ch).** Its file exports now need an account key and come under abuse.ch's terms of use, not an
  open licence.
- **Phishing.Database.** MIT, but its active list is about 11 MB, too large for low-memory computers. The HaGeZi threat
  intelligence list covers most of it.
