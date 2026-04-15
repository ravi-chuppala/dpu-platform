#!/usr/bin/env python3
"""Soften unverified P4-16 claims about Xsight Labs to defensible wording."""
from pptx import Presentation

PATH = "/home/ravi/DPU-feature-comparison/dpu_vendor_comparison.pptx"
prs = Presentation(PATH)


def set_p0(shape, text):
    p = shape.text_frame.paragraphs[0]
    if p.runs:
        p.runs[0].text = text
        for r in p.runs[1:]:
            r._r.getparent().remove(r._r)
    else:
        p.text = text


def set_cell(tbl, r, c, text):
    cell = tbl.cell(r, c)
    p = cell.text_frame.paragraphs[0]
    if p.runs:
        p.runs[0].text = text
        for rr in p.runs[1:]:
            rr._r.getparent().remove(rr._r)
    else:
        p.text = text
    for extra in cell.text_frame.paragraphs[1:]:
        extra._p.getparent().remove(extra._p)


def find(slide, name):
    for sh in slide.shapes:
        if sh.name == name:
            return sh
    return None


# ---- Slide 2: Hardware Platform Overview table ----------
# Xsight column = index 3. Row 7 = "P4 programmable" row.
s2 = prs.slides[1]
tbl = next(sh.table for sh in s2.shapes if sh.has_table)
# Find row with "P4 programmable" in col 0 to be safe
for r in range(len(tbl.rows)):
    if "P4 programmable" in tbl.cell(r, 0).text:
        set_cell(tbl, r, 3, "Programmable pipeline (P4-class)")
        break
# Also soften the "Data plane engine" row (row 6) for Xsight
for r in range(len(tbl.rows)):
    if "Data plane engine" in tbl.cell(r, 0).text:
        set_cell(tbl, r, 3, "Fully programmable data plane")
        break


# ---- Slide 5: Xsight Unique Capabilities -----------------
s5 = prs.slides[4]
# Row 2 title/body (Text 6 / Text 7)
t6 = find(s5, "Text 6")
if t6: set_p0(t6, "Fully programmable data plane pipeline")
t7 = find(s5, "Text 7")
if t7:
    set_p0(t7,
        "Programmable pipeline with broad flexibility and high radix; "
        "data plane programmability without fixed-function constraints "
        "(specific DSL / target architecture — confirm with vendor docs)")


# ---- Slide 14: Key Takeaways (index 13 after earlier inserts) ---
# Find the slide whose title contains "Takeaways"
s_key = None
for sl in prs.slides:
    t1 = find(sl, "Text 1")
    if t1 and "Takeaways" in t1.text_frame.text:
        s_key = sl; break

if s_key:
    t3 = find(s_key, "Text 3")
    if t3:
        set_p0(t3,
            "NVIDIA uses DOCA Flow → eSwitch; Intel uses P4Runtime + infrap4d / IPDK; "
            "Xsight uses SAI + SONiC-DASH on a programmable pipeline. The 5-layer model "
            "normalizes these native APIs behind a single OPI / DASH / P4Runtime contract.")


# ---- Slide 13: Orchestration Design — verify Tier 2 wording OK ----
# "Custom P4" is still fine as a Tier 2 capability; this generally applies to
# BlueField DPA and Intel IPDK. Leave as-is.


prs.save(PATH)
print("Updated Xsight claims. Re-verifying:")

# Verify
for i, s in enumerate(prs.slides, 1):
    for sh in s.shapes:
        if sh.has_text_frame and "P4-16" in sh.text_frame.text:
            print(f"  [Slide {i} {sh.name}] STILL CONTAINS P4-16: {sh.text_frame.text[:100]!r}")
        if sh.has_table:
            for row in sh.table.rows:
                for cell in row.cells:
                    if "P4-16" in cell.text:
                        print(f"  [Slide {i} TABLE] STILL CONTAINS P4-16: {cell.text!r}")
print("Done — if nothing printed above, all P4-16 claims are removed.")
