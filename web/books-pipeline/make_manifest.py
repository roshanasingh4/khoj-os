"""Write books-manifest.json, the list of NCERT books the device can download: book codes, titles, chapter file names,
and the size and sha256 of each file where known. It holds no book content.
  python make_manifest.py <catalog.json> <hashes.tsv> <out.json>
hashes.tsv: path<TAB>size<TAB>sha256 per known-good PDF (from the web-ncert-hashes workflow)."""
import json, os, sys
from set_examples import EXAMPLES

catalog, hashes, out = sys.argv[1:4]
known = {}
for line in open(hashes):
    path, size, sha = line.rstrip('\n').split('\t')
    known[os.path.basename(path)] = (int(size), sha)
books = []
for b in json.load(open(catalog)):
    names = [f"{b['key']}{i:02d}.pdf" for i in range(1, b['chapters'] + 1)]
    names += sorted(n for n in known if n.startswith(b['key']) and n not in names and not n.endswith('ps.pdf'))
    files = []
    for n in names:
        f = {'name': n}
        if n in known:
            f['size'], f['sha256'] = known[n]
        files.append(f)
    books.append({'key': b['key'], 'cls': b['cls'], 'subject': b['subject'], 'title': b['title'], 'files': files})
m = {'version': 1, 'source': 'https://ncert.nic.in/textbook/pdf', 'books': books,
     'examples': {str(k): v for k, v in EXAMPLES.items()}}
with open(out, 'w') as f:
    json.dump(m, f, ensure_ascii=False, separators=(',', ':'))
    f.write('\n')
print(len(books), 'books,', sum(len(b['files']) for b in books), 'files,',
      sum(1 for b in books for x in b['files'] if 'sha256' in x), 'with pinned hashes')
