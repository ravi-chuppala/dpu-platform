#!/usr/bin/env python3
"""Read reference pptx to understand structure, layout, and content."""
from pptx import Presentation
from pptx.util import Emu

path = "/home/ravi/shared/dpu_vendor_comparison.pptx"
prs = Presentation(path)

print(f"=== DECK: {path} ===")
print(f"Slide size: {prs.slide_width} x {prs.slide_height} EMU "
      f"({prs.slide_width/914400:.2f}\" x {prs.slide_height/914400:.2f}\")")
print(f"Total slides: {len(prs.slides)}")
print()

for i, slide in enumerate(prs.slides, 1):
    print(f"\n========== SLIDE {i} ==========")
    print(f"Layout: {slide.slide_layout.name}")
    for j, shape in enumerate(slide.shapes):
        info = f"  [{j}] {shape.shape_type} name='{shape.name}'"
        if hasattr(shape, "left") and shape.left is not None:
            info += f" pos=({shape.left/914400:.2f},{shape.top/914400:.2f}) size=({shape.width/914400:.2f}x{shape.height/914400:.2f})"
        print(info)
        if shape.has_text_frame:
            for p_idx, p in enumerate(shape.text_frame.paragraphs):
                txt = "".join(r.text for r in p.runs) or p.text
                if txt.strip():
                    sizes = [r.font.size.pt if r.font.size else None for r in p.runs]
                    bolds = [r.font.bold for r in p.runs]
                    print(f"      P{p_idx}: {txt!r}  sizes={sizes} bold={bolds}")
        if shape.has_table:
            tbl = shape.table
            print(f"      TABLE: {len(tbl.rows)}x{len(tbl.columns)}")
            for r_i, row in enumerate(tbl.rows):
                cells = [c.text.replace("\n", " | ") for c in row.cells]
                print(f"        R{r_i}: {cells}")
