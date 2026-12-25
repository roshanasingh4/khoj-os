"""Put the example searches shown in the app into <out>/index/manifest.json (run after build_index.py).
Each example was checked: the class's top-3 search results contain a passage that answers it.
  python set_examples.py <manifest.json>"""
import json, sys

EXAMPLES = {
    3: ["why do we need to drink water", "what are the parts of a plant",
        "what did chanda mama try to count", "how many legs does a spider have"],
    4: ["how do elephants live in a herd", "why should we warm up before exercise",
        "what is the maheshwar fort made of", "who is chinna in the tinkling bells"],
    5: ["who is malu bhalu", "what did the panchayat decide",
        "how do mosquitoes find us", "what is a right angle"],
    6: ["what is a map", "what are integers",
        "what are the uses of neem", "why is the sun the main source of energy"],
    7: ["how is rust formed", "what is a democracy",
        "what is the sea breeze", "what is an empire"],
    8: ["how can we reduce friction", "why do we need a constitution",
        "what is a rational number", "what is the basic unit of life"],
    9: ["what are the six fundamental rights", "what is osmosis",
        "what is a linear polynomial", "what did rutherford find about the atom"],
    10: ["what is federalism", "what causes refraction of light",
         "how does blood flow in our body", "what is rooftop rainwater harvesting"],
    11: ["what is a journal entry", "what is the big bang theory",
         "what is the right to life and personal liberty", "who gave the three laws of motion"],
    12: ["what is a partnership deed", "what is the harappan civilisation also called",
         "what is origin of replication", "what is a monopoly market"],
}

if __name__ == '__main__':
    path = sys.argv[1]
    manifest = json.load(open(path))
    for m in manifest:
        if m['cls'] in EXAMPLES:
            m['examples'] = EXAMPLES[m['cls']]
    with open(path, 'w') as f:
        json.dump(manifest, f, ensure_ascii=False, indent=1)
    print('examples set for classes', sorted(m['cls'] for m in manifest if m['cls'] in EXAMPLES))
