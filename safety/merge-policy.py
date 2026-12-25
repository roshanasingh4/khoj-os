"""Merge other components' force-installed extensions into Khoj Safety's Chromium policy (docs/contracts.md: only
safety's policy file may set ExtensionSettings). Called by install-into-rootfs.sh.

stdin: the policy JSON, a NUL byte, then an entry file { "<id>": { "installation_mode": "force_installed",
"update_url": "file:///usr/share/khoj..." } }. stdout: the merged policy. Only force-installed extensions from local
files under /usr/share/khoj are taken; "*" and ids already in the policy (Khoj Safety's own) are never changed."""
import json
import re
import sys

policy_text, entry_text = sys.stdin.read().split("\0", 1)
policy = json.loads(policy_text)
entry = json.loads(entry_text)
settings = policy["ExtensionSettings"]
if not isinstance(entry, dict) or not entry:
    sys.exit("merge-policy: the entry is not an object of extensions")
for ext_id, s in entry.items():
    if not re.fullmatch(r"[a-p]{32}", ext_id):
        sys.exit(f"merge-policy: {ext_id!r} is not an extension id")
    if not isinstance(s, dict) or s.get("installation_mode") != "force_installed" or \
            not re.fullmatch(r"file:///usr/share/khoj(-os)?/[A-Za-z0-9_./-]+\.xml", str(s.get("update_url", ""))) or \
            ".." in s["update_url"]:
        sys.exit(f"merge-policy: {ext_id} must be force_installed from an update file under /usr/share/khoj")
    if ext_id in settings:
        print(f"merge-policy: {ext_id} is already in the policy; kept as it is", file=sys.stderr)
        continue
    settings[ext_id] = {"installation_mode": "force_installed", "update_url": s["update_url"]}
    if s.get("toolbar_pin") in ("default_pinned", "default_unpinned"):
        settings[ext_id]["toolbar_pin"] = s["toolbar_pin"]
    print(f"merge-policy: added {ext_id}", file=sys.stderr)
sys.stdout.write(json.dumps(policy, indent=2) + "\n")
