#!/usr/bin/env python3
"""Full verification dump of final deck."""
from pptx import Presentation
prs = Presentation('/home/ravi/DPU-feature-comparison/dpu_vendor_comparison.pptx')

print(f"=== DECK: {len(prs.slides)} slides, {prs.slide_width/914400:.2f}\" x {prs.slide_height/914400:.2f}\" ===\n")

for i, s in enumerate(prs.slides, 1):
    print(f"\n{'='*75}\nSLIDE {i}\n{'='*75}")
    for sh in s.shapes:
        if sh.has_text_frame:
            t = sh.text_frame.text.strip()
            if t:
                print(f"  [{sh.name}] {t}")
        if sh.has_table:
            tbl = sh.table
            print(f"  === TABLE {len(tbl.rows)}x{len(tbl.columns)} ===")
            for r, row in enumerate(tbl.rows):
                cells = [c.text.replace('\n', ' / ') for c in row.cells]
                print(f"    R{r}: {cells}")
