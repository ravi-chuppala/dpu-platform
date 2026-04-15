#!/usr/bin/env python3
"""Inspect visual properties (colors, fonts, fills) of current deck."""
from pptx import Presentation
from pptx.util import Emu

prs = Presentation('/home/ravi/DPU-feature-comparison/dpu_vendor_comparison.pptx')

def rgb(c):
    try:
        return str(c.rgb) if c and c.rgb else "theme/none"
    except Exception:
        return "n/a"

for i, s in enumerate(prs.slides, 1):
    print(f"\n=== SLIDE {i} ===")
    for sh in s.shapes:
        if sh.has_text_frame:
            for p in sh.text_frame.paragraphs:
                for r in p.runs:
                    if r.text.strip():
                        sz = r.font.size.pt if r.font.size else None
                        try: col = rgb(r.font.color)
                        except: col = "?"
                        print(f"  [{sh.name}] size={sz} bold={r.font.bold} color={col} txt={r.text[:60]!r}")
                        break  # first run only
                break
        if sh.has_table:
            tbl = sh.table
            print(f"  [TABLE {len(tbl.rows)}x{len(tbl.columns)}]")
            # header row
            for c_i in range(len(tbl.columns)):
                cell = tbl.cell(0, c_i)
                fill_type = cell.fill.type
                print(f"    header[{c_i}] fill_type={fill_type} text={cell.text[:30]!r}")
            # sample row 1
            if len(tbl.rows) > 1:
                for c_i in range(min(len(tbl.columns), 4)):
                    cell = tbl.cell(1, c_i)
                    p = cell.text_frame.paragraphs[0]
                    if p.runs:
                        r = p.runs[0]
                        try: col = rgb(r.font.color)
                        except: col = "?"
                        print(f"    row1[{c_i}] col={col} bold={r.font.bold} size={r.font.size.pt if r.font.size else None} text={cell.text!r}")
