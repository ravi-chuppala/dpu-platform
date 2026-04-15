#!/usr/bin/env python3
"""Apply review fixes to the deck."""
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

# --- Slide 2: Hardware Platform Overview — refine Xsight row data --------
s2 = prs.slides[1]
tbl = next(sh.table for sh in s2.shapes if sh.has_table)
# Xsight column is index 3
xsight_fixed = [
    "Xsight Labs E1-Series",
    "Up to 800 Gb/s",                         # line rate
    "Arm Neoverse (multi-core)",              # Arm cores
    "DDR5 (configurable capacity)",           # Memory
    "Gen 5 x16",                              # PCIe
    "X-Silicon programmable MAC",             # NIC core
    "Fully P4-programmable pipeline",         # Data plane engine
    "Native P4-16",                           # P4 programmable
    "~100–150 W",                             # Power
    "Sampling / early adopter",               # Status
]
for r, v in enumerate(xsight_fixed):
    set_cell(tbl, r, 3, v)

# Also tighten Intel PCIe wording (row 4) — keep "Gen 4 x16"
# Intel line rate: E2100 is positioned as 200G (2×100G). Keep as-is.

# --- Slide 8: Storage & Security matrix — fix Intel MACsec ---------------
# Slide index 7 (0-based) after Broadcom removal
s8 = prs.slides[7]
tbl = next(sh.table for sh in s8.shapes if sh.has_table)
# Row 9 = MACsec; col 2 = Intel IPU E2100; should be ✓ (E2100 supports MACsec)
set_cell(tbl, 9, 2, "✓")

# --- Slide 12: Key Takeaways — update "four-layer" to 5-layer ------------
s12 = prs.slides[11]
for sh in s12.shapes:
    if sh.has_text_frame and "four-layer" in sh.text_frame.text:
        set_p0(sh,
            "The five-layer architecture (Intent → Orchestration → Service Abstraction → "
            "Vendor Drivers → HW Offload APIs) is validated by this analysis.")

# --- Slide 2: verify BlueField-3 PCIe Gen 5 — correct ---------------------
# --- Slide 5: verify Xsight claims — tighten one line ---------------------
s5 = prs.slides[4]
for sh in s5.shapes:
    if sh.has_text_frame and "Native P4 dataplane with highest flexibility" in sh.text_frame.text:
        set_p0(sh,
            "Native P4-16 dataplane with broad flexibility and high radix; minimal fixed-function constraints")

prs.save(PATH)
print("Fixes applied.")
