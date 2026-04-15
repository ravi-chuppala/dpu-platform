#!/usr/bin/env python3
"""Fix slide order and one remaining P4 reference on Slide 5."""
from pptx import Presentation

PATH = "/home/ravi/DPU-feature-comparison/dpu_vendor_comparison.pptx"
prs = Presentation(PATH)


def move_slide(prs, from_idx, to_idx):
    """Move a slide from one position to another in the sldIdLst."""
    sldIdLst = prs.slides._sldIdLst
    slides = list(sldIdLst)
    slide_el = slides[from_idx]
    sldIdLst.remove(slide_el)
    slides = list(sldIdLst)
    if to_idx >= len(slides):
        sldIdLst.append(slide_el)
    else:
        sldIdLst.insert(list(sldIdLst).index(slides[to_idx]), slide_el)


# Current order (0-indexed):
#   10: Presence ≠ Abstraction
#   11: Key Takeaways
#   12: Thank You
#   13: Capability Manifest
#   14: Orchestration Design
# Target:
#   10: Presence
#   11: Capability Manifest
#   12: Orchestration Design
#   13: Key Takeaways
#   14: Thank You

# Step 1: move index 13 (CapMan) to index 11
move_slide(prs, 13, 11)
# After: 10:Presence, 11:CapMan, 12:KeyTake, 13:Thanks, 14:OrchDesign

# Step 2: move index 14 (OrchDesign) to index 12
move_slide(prs, 14, 12)
# After: 10:Presence, 11:CapMan, 12:OrchDesign, 13:KeyTake, 14:Thanks


# --- Fix lingering P4 reference on Slide 5 ---
# After reorder, Slide 5 (BF-Xsight-Intel sequence is slide 4,5,6) is still at index 4
s5 = prs.slides[4]
for sh in s5.shapes:
    if sh.has_text_frame:
        t = sh.text_frame.text
        if "native in P4 pipeline" in t:
            p = sh.text_frame.paragraphs[0]
            if p.runs:
                p.runs[0].text = t.replace("native in P4 pipeline",
                                            "native in the programmable pipeline")
                for r in p.runs[1:]:
                    r._r.getparent().remove(r._r)

# Also clean up Slide 5 "Open ecosystem (SONiC / SAI / P4)" to keep it general
# (Xsight's participation in the P4 ecosystem is plausible but not verified;
#  safer to just say SONiC / SAI / open programmability)
for sh in s5.shapes:
    if sh.has_text_frame and "Open ecosystem (SONiC / SAI / P4)" in sh.text_frame.text:
        p = sh.text_frame.paragraphs[0]
        if p.runs:
            p.runs[0].text = "Open ecosystem (SONiC / SAI / OPI)"
            for r in p.runs[1:]:
                r._r.getparent().remove(r._r)


prs.save(PATH)

# Re-verify
prs = Presentation(PATH)
print("Final slide order:")
for i, s in enumerate(prs.slides, 1):
    title = None
    for sh in s.shapes:
        if sh.has_text_frame and sh.text_frame.text.strip():
            first = sh.text_frame.text.split("\n")[0].strip()
            if first:
                title = first; break
    print(f"  {i:2}. {title}")

# P4 check
print("\nP4 claims still in Xsight slide:")
for sh in prs.slides[4].shapes:
    if sh.has_text_frame and "P4" in sh.text_frame.text:
        print(f"  - {sh.text_frame.text[:100]!r}")
