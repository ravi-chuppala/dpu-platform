#!/usr/bin/env python3
"""
Clone /home/ravi/shared/dpu_vendor_comparison.pptx and modify in place:
  - Remove AMD Pensando and Broadcom Stingray references
  - Replace with Xsight Labs
  - Final vendors: NVIDIA BlueField · Intel IPU · Xsight Labs
Output: /home/ravi/DPU-feature-comparison/dpu_vendor_comparison.pptx
"""
import copy
import shutil
from pptx import Presentation
from lxml import etree

SRC = "/home/ravi/shared/dpu_vendor_comparison.pptx"
DST = "/home/ravi/DPU-feature-comparison/dpu_vendor_comparison.pptx"

shutil.copy(SRC, DST)
prs = Presentation(DST)

# --- helpers -------------------------------------------------------------

def replace_run_text(run, new_text):
    run.text = new_text

def set_paragraph_text(paragraph, new_text):
    """Keep first run's formatting, set text, drop extra runs."""
    runs = paragraph.runs
    if runs:
        runs[0].text = new_text
        for r in runs[1:]:
            r._r.getparent().remove(r._r)
    else:
        # no runs – create one via pptx API
        paragraph.text = new_text

def set_tf_paragraph(shape, p_index, new_text):
    tf = shape.text_frame
    while len(tf.paragraphs) <= p_index:
        tf.add_paragraph()
    set_paragraph_text(tf.paragraphs[p_index], new_text)

def set_tf_multi(shape, lines):
    """Replace all paragraphs of a text frame with given lines, preserving
    formatting of the first paragraph (copied for new ones)."""
    tf = shape.text_frame
    # preserve first paragraph xml as template
    first_p = tf.paragraphs[0]
    template_xml = copy.deepcopy(first_p._p)
    # remove all paragraphs
    txBody = first_p._p.getparent()
    for p in list(txBody.findall(etree.QName(first_p._p.tag).text)):
        if p.tag.endswith("}p"):
            txBody.remove(p)
    # re-add
    for i, line in enumerate(lines):
        new_p = copy.deepcopy(template_xml)
        # clear existing runs' text, keep first run's formatting
        ns = {"a": "http://schemas.openxmlformats.org/drawingml/2006/main"}
        runs = new_p.findall("a:r", ns)
        if runs:
            # keep first run, drop rest
            for r in runs[1:]:
                new_p.remove(r)
            t = runs[0].find("a:t", ns)
            if t is not None:
                t.text = line
        else:
            # create run
            r = etree.SubElement(new_p, "{http://schemas.openxmlformats.org/drawingml/2006/main}r")
            t = etree.SubElement(r, "{http://schemas.openxmlformats.org/drawingml/2006/main}t")
            t.text = line
        txBody.append(new_p)

def find_shape_by_name(slide, name):
    for sh in slide.shapes:
        if sh.name == name:
            return sh
    return None

def set_table_cell(tbl, row, col, text):
    cell = tbl.cell(row, col)
    tf = cell.text_frame
    # keep first paragraph/run formatting
    p0 = tf.paragraphs[0]
    if p0.runs:
        p0.runs[0].text = text
        for r in p0.runs[1:]:
            r._r.getparent().remove(r._r)
    else:
        p0.text = text
    # remove extra paragraphs
    for p in tf.paragraphs[1:]:
        p._p.getparent().remove(p._p)

def remove_table_column(tbl, col_index):
    """Remove a column from a pptx table via XML."""
    tbl_xml = tbl._tbl
    ns = {"a": "http://schemas.openxmlformats.org/drawingml/2006/main"}
    # remove gridCol at index
    grid = tbl_xml.find("a:tblGrid", ns)
    grid_cols = grid.findall("a:gridCol", ns)
    grid.remove(grid_cols[col_index])
    # remove tc at index in each row
    for tr in tbl_xml.findall("a:tr", ns):
        tcs = tr.findall("a:tc", ns)
        tr.remove(tcs[col_index])

def remove_slide(prs, index):
    xml_slides = prs.slides._sldIdLst
    slides = list(xml_slides)
    slide_id = slides[index]
    rId = slide_id.get("{http://schemas.openxmlformats.org/officeDocument/2006/relationships}id")
    prs.part.drop_rel(rId)
    xml_slides.remove(slide_id)

# --- SLIDE 1: title ------------------------------------------------------
s1 = prs.slides[0]
t4 = find_shape_by_name(s1, "Text 4")  # vendor list under accent bar
if t4:
    set_tf_paragraph(t4, 0, "NVIDIA BlueField  ·  Intel IPU  ·  Xsight Labs")

# --- SLIDE 2: Vendor Hardware Platform Overview (10x5 table) -------------
s2 = prs.slides[1]
tbl_shape = None
for sh in s2.shapes:
    if sh.has_table:
        tbl_shape = sh; break
tbl = tbl_shape.table

# Reassign columns:
#   col0 = Specification (keep)
#   col1 = NVIDIA BlueField-3 (keep)
#   col2 = was Pensando → replace with Intel IPU E2100 content
#   col3 = was Intel → replace with Xsight Labs content
#   col4 = Broadcom → remove

# New data for col2 (Intel) and col3 (Xsight)
intel_col = [
    "Intel IPU E2100",
    "200 Gb/s",
    "16× Neoverse N1",
    "48 GB LPDDR4x",
    "Gen 4 x16",
    "Integrated Ethernet",
    "P4 pipeline (FXP / ICE)",
    "P4 via infrap4d / IPDK",
    "75–150 W",
    "Shipping (GA)",
]
xsight_col = [
    "Xsight Labs E1-Series",
    "Up to 800 Gb/s (switch-class)",
    "Arm Neoverse + prog. pipeline",
    "Configurable (HBM/DDR5)",
    "Gen 5",
    "Integrated X-Silicon MAC",
    "Fully P4-programmable pipeline",
    "Native P4-16",
    "~100–150 W",
    "Sampling / early adopter",
]

for r in range(10):
    set_table_cell(tbl, r, 2, intel_col[r])
    set_table_cell(tbl, r, 3, xsight_col[r])

# remove Broadcom column (index 4)
remove_table_column(tbl, 4)

# --- SLIDE 3: Common Offloadable Features --------------------------------
# Only the subtitle references vendors by name
s3 = prs.slides[2]
for sh in s3.shapes:
    if sh.name == "Text 2" and sh.has_text_frame:
        txt = sh.text_frame.text
        if "NVIDIA" in txt and "Broadcom" in txt:
            set_tf_paragraph(sh, 0,
                "Features supported across NVIDIA BlueField, Intel IPU, and Xsight Labs DPU platforms")

# --- SLIDE 4: NVIDIA BlueField unique — keep as-is -----------------------

# --- SLIDE 5: was AMD Pensando — replace with Xsight Labs ----------------
s5 = prs.slides[4]
# Title
for sh in s5.shapes:
    if sh.name == "Text 1":
        set_tf_paragraph(sh, 0, "Xsight Labs — Unique Offload Capabilities")

# The 8 (title, desc) pairs — pattern: Text3/Text4, Text6/Text7, Text9/Text10,
# Text12/Text13, Text15/Text16, Text18/Text19, Text21/Text22, Text24/Text25
xsight_rows = [
    ("Switch-class 800 Gb/s throughput",
     "Highest line-rate of any DPU — designed for hyperscale east-west fabrics and AI networks"),
    ("Fully P4-16 programmable pipeline",
     "Native P4 dataplane with highest flexibility + radix; no fixed-function restrictions"),
    ("SONiC-DASH native support",
     "DASH APIs as first-class citizen — ideal for cloud VPC gateways, NAT, LB at scale"),
    ("SAI-based control plane",
     "Switch Abstraction Interface standardizes L2/L3/ACL/QoS object programming"),
    ("High-radix port configuration",
     "Flexible breakout: 2×400G, 4×200G, 8×100G — single SKU covers many fabric roles"),
    ("Open ecosystem (SONiC / SAI / P4)",
     "No vendor-locked SDK; integrates cleanly with community tooling and OPI"),
    ("Inline IPsec + crypto offload",
     "Line-rate encryption in pipeline for zero-trust underlay and tenant isolation"),
    ("Rich in-band telemetry (INT)",
     "Per-packet latency, drop-reason, path tracing native in P4 pipeline"),
]

row_shapes = [
    ("Text 3", "Text 4"),
    ("Text 6", "Text 7"),
    ("Text 9", "Text 10"),
    ("Text 12", "Text 13"),
    ("Text 15", "Text 16"),
    ("Text 18", "Text 19"),
    ("Text 21", "Text 22"),
    ("Text 24", "Text 25"),
]
for (title_name, desc_name), (title, desc) in zip(row_shapes, xsight_rows):
    t_sh = find_shape_by_name(s5, title_name)
    d_sh = find_shape_by_name(s5, desc_name)
    if t_sh: set_tf_paragraph(t_sh, 0, title)
    if d_sh: set_tf_paragraph(d_sh, 0, desc)

# --- SLIDE 6: Intel IPU unique — keep as-is ------------------------------

# --- SLIDE 7: Broadcom Stingray — remove entirely -----------------------
# defer removal until after all edits by index to avoid reindexing
# (we'll remove at the end)

# --- SLIDE 8: Networking Offload Comparison Matrix (14x5) ----------------
s8 = prs.slides[7]
tbl = None
for sh in s8.shapes:
    if sh.has_table: tbl = sh.table; break

# Networking feature rows — reassign col2 → Intel, col3 → Xsight, drop col4
# Original: [Feature, NV BF-3, AMD Pensando, Intel E2100, Broadcom SR]
# Target:   [Feature, NV BF-3, Intel E2100, Xsight Labs]
net_intel = ["Intel IPU E2100",
             "✓", "✓", "✗", "✗", "✓", "✓", "✓", "~", "✓", "✓", "~", "✗", "✗"]
net_xsight = ["Xsight Labs",
              "✓", "✓", "~", "~", "✓", "✓", "✓", "✓", "✓", "~", "✓", "✗", "✗"]
for r in range(14):
    set_table_cell(tbl, r, 2, net_intel[r])
    set_table_cell(tbl, r, 3, net_xsight[r])
remove_table_column(tbl, 4)

# --- SLIDE 9: Storage & Security Offload Comparison (15x5) ---------------
s9 = prs.slides[8]
tbl = None
for sh in s9.shapes:
    if sh.has_table: tbl = sh.table; break

stor_intel = ["Intel IPU E2100",
              "✓", "✓", "✓", "✓", "✗", "✗", "✓", "✓", "✗", "✓", "~", "~", "✓", "✓"]
stor_xsight = ["Xsight Labs",
               "✓", "✗", "~", "✗", "✗", "✗", "✓", "~", "✗", "✓", "✓", "✓", "✓", "✓"]
for r in range(15):
    set_table_cell(tbl, r, 2, stor_intel[r])
    set_table_cell(tbl, r, 3, stor_xsight[r])
remove_table_column(tbl, 4)

# --- SLIDE 10 & 11: leaf → DPU / leaf-remaining — keep as-is -------------

# --- SLIDE 12: Architectural Recommendations (4 vendor boxes) ------------
s12 = prs.slides[11]
# Box 2 title was "AMD Pensando Elba / Salina" → replace with Intel IPU E2100 content
# Box 3 was Intel IPU → replace with Xsight Labs
# Box 4 was Broadcom → replace with combined note or just use Xsight
# Actually cleanest: keep 3 boxes populated, zero out the 4th.

# Slide 12 shape name mapping (from dump):
#  BF box: Text 5 (title), Text 6 (desc)
#  Pensando box: Text 10 (title), Text 11 (desc)
#  Intel box: Text 15 (title), Text 16 (desc)
#  Broadcom box: Text 20 (title), Text 21 (desc)

box2_title = "Intel IPU E2100"
box2_desc = ("Best for hyperscaler-style infra separation, P4-programmable pipeline via IPDK/infrap4d, "
             "NVMe/virtio-blk emulation, and environments with Intel QAT investment.")
box3_title = "Xsight Labs E1-Series"
box3_desc = ("Best for switch-class 800G fabrics, SONiC-DASH VPC gateways, fully P4-programmable "
             "pipelines, and open SAI/SONiC ecosystems at hyperscale radix.")
# 4th box → guidance / summary row instead of a vendor
box4_title = "Selection Guidance"
box4_desc = ("AI / GPU clusters → BlueField.  Cloud SDN & storage disaggregation → Intel IPU.  "
             "East-west fabrics & DASH VPCs → Xsight Labs.")

mapping = [
    ("Text 10", "Text 11", box2_title, box2_desc),
    ("Text 15", "Text 16", box3_title, box3_desc),
    ("Text 20", "Text 21", box4_title, box4_desc),
]
for t_name, d_name, title, desc in mapping:
    t_sh = find_shape_by_name(s12, t_name)
    d_sh = find_shape_by_name(s12, d_name)
    if t_sh: set_tf_paragraph(t_sh, 0, title)
    if d_sh: set_tf_paragraph(d_sh, 0, desc)

# --- SLIDE 13: Key Takeaways ---------------------------------------------
s13 = prs.slides[12]
# Paragraphs referencing vendors are Text 3 and Text 7
t3 = find_shape_by_name(s13, "Text 3")
if t3:
    set_tf_paragraph(t3, 0,
        "NVIDIA uses DOCA Flow → eSwitch; Intel uses P4Runtime + infrap4d / IPDK; "
        "Xsight uses SAI + native P4-16 + SONiC-DASH. No common data plane API — abstraction layer is required.")
t7 = find_shape_by_name(s13, "Text 7")
if t7:
    set_tf_paragraph(t7, 0,
        "Priority order for vendor adapter development: "
        "NVIDIA BlueField (DOCA/HBN) → Intel IPU (P4Runtime/IPDK) → Xsight Labs (SAI/DASH/P4-16).")

# --- SLIDE 14: Thank You — keep -----------------------------------------

# --- Finally: remove the Broadcom unique-capabilities slide (original #7) ---
# indices after removal shift; remove by original index 6 (0-based)
remove_slide(prs, 6)

prs.save(DST)
print(f"Saved: {DST}")
print(f"Slides: {len(prs.slides)}")
