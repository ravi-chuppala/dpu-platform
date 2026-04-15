#!/usr/bin/env python3
"""Design polish pass on dpu_vendor_comparison.pptx."""
from pptx import Presentation
from pptx.util import Pt, Emu
from pptx.dml.color import RGBColor

PATH = "/home/ravi/DPU-feature-comparison/dpu_vendor_comparison.pptx"
prs = Presentation(PATH)

TEAL  = RGBColor(0x0D, 0x94, 0x88)   # ✓
AMBER = RGBColor(0xF5, 0x9E, 0x0B)   # ~
RED   = RGBColor(0xDC, 0x26, 0x26)   # ✗
SLATE = RGBColor(0x1E, 0x29, 0x3B)
BODY  = RGBColor(0x33, 0x41, 0x55)
MUTED = RGBColor(0x94, 0xA3, 0xB8)

SYMBOL_COLOR = {"✓": TEAL, "~": AMBER, "✗": RED}


def style_run(run, *, size=None, bold=None, color=None):
    if size is not None:  run.font.size = Pt(size)
    if bold is not None:  run.font.bold = bold
    if color is not None: run.font.color.rgb = color


# ---------- FIX 1: Matrix tables (slides 7 & 8) ----------
# Normalize every symbol cell's color/bold/size based on its current symbol.
for idx in [6, 7]:  # slides 7, 8
    s = prs.slides[idx]
    tbl = next(sh.table for sh in s.shapes if sh.has_table)
    for r in range(1, len(tbl.rows)):
        for c in range(1, len(tbl.columns)):
            cell = tbl.cell(r, c)
            txt = cell.text.strip()
            if txt in SYMBOL_COLOR:
                p = cell.text_frame.paragraphs[0]
                for run in p.runs:
                    style_run(run, size=14, bold=True, color=SYMBOL_COLOR[txt])


# ---------- FIX 2: Slide 2 hardware table — bump body text size ----------
s2 = prs.slides[1]
tbl = next(sh.table for sh in s2.shapes if sh.has_table)
# Header row (r=0) — keep, but ensure bold and size 11
for c in range(len(tbl.columns)):
    cell = tbl.cell(0, c)
    for run in cell.text_frame.paragraphs[0].runs:
        style_run(run, size=11, bold=True)
# Body rows (r=1..9)
for r in range(1, len(tbl.rows)):
    for c in range(len(tbl.columns)):
        cell = tbl.cell(r, c)
        for run in cell.text_frame.paragraphs[0].runs:
            if c == 0:
                style_run(run, size=10.5, bold=True, color=SLATE)
            else:
                style_run(run, size=10.5, bold=None, color=BODY)


# ---------- FIX 3: Matrix table body readability (slides 7,8) ----------
# First column label at 9pt is cramped; bump to 10.5pt.
for idx in [6, 7]:
    s = prs.slides[idx]
    tbl = next(sh.table for sh in s.shapes if sh.has_table)
    # Header row — stronger
    for c in range(len(tbl.columns)):
        cell = tbl.cell(0, c)
        for run in cell.text_frame.paragraphs[0].runs:
            style_run(run, size=11, bold=True)
    # First-column feature names
    for r in range(1, len(tbl.rows)):
        cell = tbl.cell(r, 0)
        for run in cell.text_frame.paragraphs[0].runs:
            style_run(run, size=10.5, bold=True, color=SLATE)


# ---------- FIX 4: Slides 9 & 10 leaf-function tables — bump body size ----
for idx in [8, 9]:
    s = prs.slides[idx]
    tbl = next(sh.table for sh in s.shapes if sh.has_table)
    for c in range(len(tbl.columns)):
        cell = tbl.cell(0, c)
        for run in cell.text_frame.paragraphs[0].runs:
            style_run(run, size=11, bold=True)
    for r in range(1, len(tbl.rows)):
        for c in range(len(tbl.columns)):
            cell = tbl.cell(r, c)
            for run in cell.text_frame.paragraphs[0].runs:
                if c == 0:
                    style_run(run, size=10.5, bold=True, color=SLATE)
                else:
                    style_run(run, size=10.5, bold=None, color=BODY)


# ---------- FIX 5: Slide 11 — differentiate "Selection Guidance" box ----
# It sits in the 4th slot but is guidance, not a vendor. Recolor its accent.
# Find the 4th vendor box title shape (Text 20) and body (Text 21).
# Also find its left accent stripe shape (original reference used a small
# vertical accent). We can tint "Selection Guidance" title differently
# and shift its label prefix for clarity.
s11 = prs.slides[10]
for sh in s11.shapes:
    if sh.name == "Text 20" and sh.has_text_frame:
        # Give it an icon-style prefix and distinct color
        p = sh.text_frame.paragraphs[0]
        if p.runs:
            p.runs[0].text = "Selection Guidance"
            style_run(p.runs[0], color=RGBColor(0xF5, 0x9E, 0x0B))  # amber
    if sh.name == "Text 21" and sh.has_text_frame:
        p = sh.text_frame.paragraphs[0]
        for run in p.runs:
            style_run(run, color=RGBColor(0xCB, 0xD5, 0xE1))  # slightly lighter


# ---------- FIX 6: Slide 5 body descriptor rows — ensure consistent size
# Xsight slide had mixed paragraph baseline; re-pin all Text 4/7/10/... to 9.5pt
xsight_body = ["Text 4","Text 7","Text 10","Text 13","Text 16","Text 19","Text 22","Text 25"]
for sh in prs.slides[4].shapes:
    if sh.name in xsight_body and sh.has_text_frame:
        for p in sh.text_frame.paragraphs:
            for run in p.runs:
                style_run(run, size=9.5, color=BODY)


# ---------- FIX 7: Title slide — brighten subtitle slightly ----------
s1 = prs.slides[0]
for sh in s1.shapes:
    if sh.name == "Text 4" and sh.has_text_frame:  # vendor line
        for run in sh.text_frame.paragraphs[0].runs:
            style_run(run, color=RGBColor(0xCB, 0xD5, 0xE1), size=14, bold=True)
    if sh.name == "Text 5" and sh.has_text_frame:  # tagline
        for run in sh.text_frame.paragraphs[0].runs:
            style_run(run, color=RGBColor(0x64, 0x74, 0x8B))


# ---------- FIX 8: Key Takeaways (slide 12) — soften body to BODY color ---
s12 = prs.slides[11]
for sh in s12.shapes:
    if sh.name in {"Text 2","Text 3","Text 4","Text 5","Text 6","Text 7"} and sh.has_text_frame:
        for p in sh.text_frame.paragraphs:
            for run in p.runs:
                style_run(run, size=12, color=BODY)


prs.save(PATH)
print("Polish pass complete.")
