"""Write a small made-up demo book (our own text, not NCERT) for CI tests of the pipeline and the books screen.
  python make_demo_book.py <work dir>      (writes <work>/catalog_demo.json and <work>/pdf/demo1/demo10N.pdf)"""
import json, os, sys
import pymupdf

work = sys.argv[1]
CHAPTERS = [
    ("Maps and Directions", [
        "A map is a drawing of a place as seen from above. It shows where things are, such as roads, rivers, "
        "schools and villages. A map is usually drawn to a scale, so a small distance on the paper stands for a "
        "large distance on the ground. Most maps show north at the top.",
        "Maps use symbols to save space. A blue line can stand for a river, a small cross for a hospital and a "
        "green patch for a forest. The key of a map explains what each symbol means. With a map and the four "
        "directions, north, south, east and west, you can find your way to a new place.",
    ]),
    ("Numbers Below Zero", [
        "Integers are the counting numbers, zero, and the negative numbers. Numbers like 3, 0 and minus 5 are all "
        "integers. Negative integers are used when we go below a starting point, for example a temperature of "
        "minus 2 degrees on a cold night in the mountains.",
        "On a number line, integers to the right of zero are positive and those to the left are negative. "
        "When we add a positive integer we move to the right, and when we add a negative integer we move to the left.",
    ]),
    ("Plants Around Us and the Sun", [
        "The neem tree grows in many parts of India. Its leaves are bitter. People use neem twigs to clean their "
        "teeth, and dried neem leaves are kept with stored grain and clothes to keep insects away. Neem is one "
        "of the many uses of plants in our daily life.",
        "The Sun is the main source of energy for the Earth. Green plants use sunlight to make their food, and "
        "animals eat plants or other animals, so the energy in almost all our food first came from the Sun. "
        "The Sun also warms the land and water and drives the winds and the rain.",
    ]),
]

d = os.path.join(work, 'pdf', 'demo1')
os.makedirs(d, exist_ok=True)
for i, (title, paras) in enumerate(CHAPTERS, 1):
    doc = pymupdf.open()
    for pi, para in enumerate(paras):
        page = doc.new_page(width=595, height=842)
        if pi == 0:
            page.insert_text((60, 90), title, fontsize=24)
        box = pymupdf.Rect(60, 130, 535, 760)
        page.insert_textbox(box, (para + ' ') * 2, fontsize=12, lineheight=1.4)
        page.insert_text((290, 810), str(pi + 1 + 10 * i), fontsize=10)
    doc.save(os.path.join(d, f'demo1{i:02d}.pdf'))
json.dump([dict(key='demo1', cls=6, subject='Science', title='Demo Book (not NCERT)', chapters=len(CHAPTERS))],
          open(os.path.join(work, 'catalog_demo.json'), 'w'), indent=1)
print('demo book:', len(CHAPTERS), 'chapters')
