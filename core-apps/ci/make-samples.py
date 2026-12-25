#!/usr/bin/env python3
"""Sample files for the core-apps screenshots: a one-page lesson PDF and a note. make-samples.py <home>"""
import os
import sys

home = sys.argv[1]
lines = [
    (28, 760, "Chapter 11: Light, Shadows and Reflections"),
    (14, 724, "Class 7 Science"),
    (12, 690, "1. Light travels in a straight line. This is why we see sharp shadows."),
    (12, 670, "2. Objects that let light pass through them are called transparent."),
    (12, 650, "3. A shadow forms when an opaque object blocks the light."),
    (12, 630, "4. A mirror changes the direction of light that falls on it. This is reflection."),
    (14, 590, "Activity"),
    (12, 566, "Make a pinhole camera with a box, a sheet of butter paper and a pin."),
    (12, 546, "Point it at a bright window. What do you see on the paper?"),
]
ops = ["0.13 0.34 0.85 rg 50 790 495 4 re f", "0 0 0 rg"]
for size, y, text in lines:
    t = text.replace("\\", "\\\\").replace("(", "\\(").replace(")", "\\)")
    ops.append(f"BT /F1 {size} Tf 50 {y} Td ({t}) Tj ET")
stream = "\n".join(ops).encode()
objs = [
    b"<< /Type /Catalog /Pages 2 0 R >>",
    b"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
    b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
    b"<< /Length %d >>\nstream\n" % len(stream) + stream + b"\nendstream",
    b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
]
out = bytearray(b"%PDF-1.4\n")
offs = []
for i, o in enumerate(objs, 1):
    offs.append(len(out))
    out += b"%d 0 obj\n" % i + o + b"\nendobj\n"
x = len(out)
out += b"xref\n0 %d\n0000000000 65535 f \n" % (len(objs) + 1)
for o in offs:
    out += b"%010d 00000 n \n" % o
out += b"trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n" % (len(objs) + 1, x)
os.makedirs(os.path.join(home, "Documents"), exist_ok=True)
with open(os.path.join(home, "Documents", "Science - Light and shadows.pdf"), "wb") as f:
    f.write(out)
with open(os.path.join(home, "Documents", "Homework.txt"), "w", encoding="utf-8") as f:
    f.write("Homework for Monday\n\n"
            "Science: draw the pinhole camera and label its parts.\n"
            "Maths: exercise 4.2, questions 1 to 6.\n"
            "Hindi: पाठ 5 पढ़ें और नए शब्द लिखें।\n")
print("samples written")
