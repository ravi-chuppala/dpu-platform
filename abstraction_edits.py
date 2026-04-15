#!/usr/bin/env python3
"""
Apply 5 abstraction-design edits to dpu_vendor_comparison.pptx:
 1) Re-tier Slide 3 (Common Features) → Tier 0 / 1 / 2 + design rule box
 2) Insert new slide: "Feature Presence ≠ Abstraction Compatibility"
 3) Insert new slide: "Capability Manifest"
 4) Replace Slide 11 "Selection Guidance" box → "Where Abstraction Hides vs. Leaks"
 5) Flip Slide 12 (Key Takeaways) — 'myth' framing → motivation
"""
import copy
from pptx import Presentation
from pptx.util import Pt, Inches, Emu
from pptx.dml.color import RGBColor
from pptx.enum.shapes import MSO_SHAPE
from pptx.enum.text import PP_ALIGN
from lxml import etree
from copy import deepcopy

PATH = "/home/ravi/DPU-feature-comparison/dpu_vendor_comparison.pptx"
prs = Presentation(PATH)

TEAL  = RGBColor(0x0D, 0x94, 0x88)
AMBER = RGBColor(0xF5, 0x9E, 0x0B)
RED   = RGBColor(0xDC, 0x26, 0x26)
SLATE = RGBColor(0x1E, 0x29, 0x3B)
BODY  = RGBColor(0x33, 0x41, 0x55)
MUTED = RGBColor(0x94, 0xA3, 0xB8)
LIGHT_SLATE = RGBColor(0xCB, 0xD5, 0xE1)
NAVY  = RGBColor(0x0F, 0x17, 0x2A)
LIGHT = RGBColor(0xF1, 0xF5, 0xF9)
WHITE = RGBColor(0xFF, 0xFF, 0xFF)


def set_p0(shape, text, *, size=None, bold=None, color=None):
    p = shape.text_frame.paragraphs[0]
    if p.runs:
        p.runs[0].text = text
        for r in p.runs[1:]:
            r._r.getparent().remove(r._r)
        r0 = p.runs[0]
        if size is not None:  r0.font.size = Pt(size)
        if bold is not None:  r0.font.bold = bold
        if color is not None: r0.font.color.rgb = color
    else:
        p.text = text


def replace_paragraphs(shape, lines, *, size=10, color=BODY, bold=False):
    """Replace all text-frame content with the given lines preserving first-para formatting."""
    tf = shape.text_frame
    first_p = tf.paragraphs[0]
    tmpl = deepcopy(first_p._p)
    txBody = first_p._p.getparent()
    ns = "http://schemas.openxmlformats.org/drawingml/2006/main"
    # remove all paragraphs
    for p in list(txBody.findall(f"{{{ns}}}p")):
        txBody.remove(p)
    for line in lines:
        new_p = deepcopy(tmpl)
        runs = new_p.findall(f"{{{ns}}}r")
        if runs:
            # keep first, drop rest
            for rr in runs[1:]:
                new_p.remove(rr)
            t = runs[0].find(f"{{{ns}}}t")
            if t is not None: t.text = line
        txBody.append(new_p)
    # Style all runs
    for p in tf.paragraphs:
        for r in p.runs:
            r.font.size = Pt(size)
            r.font.bold = bold
            r.font.color.rgb = color


def find(slide, name):
    for sh in slide.shapes:
        if sh.name == name:
            return sh
    return None


# =============================================================
# EDIT 1 — Slide 3 re-tier
# =============================================================
s3 = prs.slides[2]
# Title
set_p0(find(s3, "Text 1"), "Common Features — Abstraction Tiers")
set_p0(find(s3, "Text 2"),
       "Presence vs. portability — features grouped by how cleanly they abstract across NVIDIA BlueField, Intel IPU, and Xsight Labs")

# Top-left box → Tier 0
set_p0(find(s3, "Text 6"), "Tier 0 — Fully Portable", size=15, bold=True, color=SLATE)
replace_paragraphs(find(s3, "Text 7"), [
    "SR-IOV / VF passthrough",
    "VXLAN encap / decap",
    "Basic L2/L3 forwarding, ACLs",
    "Inline IPsec (at capability level)",
    "Telemetry: INT, IPFIX, sFlow",
    "Secure boot + attestation (RoT)",
    "Abstraction hides vendor entirely",
], size=10, color=BODY)

# Top-right box → Tier 1
set_p0(find(s3, "Text 11"), "Tier 1 — Translation Required", size=15, bold=True, color=SLATE)
replace_paragraphs(find(s3, "Text 12"), [
    "OVS flow offload (rte_flow / tc-flower)",
    "Connection tracking (conntrack)",
    "NAT (SNAT / DNAT / PAT)",
    "RDMA / RoCEv2 (BF + Intel)",
    "TLS / kTLS offload",
    "Adapter translates per vendor SDK",
], size=10, color=BODY)

# Bottom-left box → Tier 2
set_p0(find(s3, "Text 16"), "Tier 2 — Capability-Gated", size=15, bold=True, color=SLATE)
replace_paragraphs(find(s3, "Text 17"), [
    "NVMe-oF target / device emulation",
    "Custom P4 pipelines (per vendor)",
    "Hardware regex / DPI (BF only)",
    "QAT compression (Intel only)",
    "GPUDirect / InfiniBand (BF only)",
    "800G switch fabric (Xsight only)",
    "Abstraction surfaces — does not hide",
], size=10, color=BODY)

# Bottom-right box → Design rule
set_p0(find(s3, "Text 21"), "Abstraction Design Rule", size=15, bold=True, color=TEAL)
replace_paragraphs(find(s3, "Text 22"), [
    "Tier 0 → hide (common API)",
    "Tier 1 → translate (per-vendor adapter)",
    "Tier 2 → expose via capability flag",
    "Every feature has a SW fallback rule",
    "Reject or degrade — never silent fail",
    "Capability manifest is the contract",
], size=10, color=BODY)


# =============================================================
# Helper: build new slide from scratch in matching style
# =============================================================
BLANK = prs.slide_layouts[0]  # only one layout exists ("DEFAULT")
SW, SH = prs.slide_width, prs.slide_height


def add_slide_title(slide, text, subtitle=None):
    # Thin teal accent bar at top (matching reference style)
    bar = slide.shapes.add_shape(MSO_SHAPE.RECTANGLE, 0, 0, SW, Emu(54864))  # 0.06"
    bar.fill.solid(); bar.fill.fore_color.rgb = TEAL; bar.line.fill.background()
    # Title
    tb = slide.shapes.add_textbox(Inches(0.8), Inches(0.2), Inches(9.0), Inches(0.5))
    p = tb.text_frame.paragraphs[0]; p.text = text
    r = p.runs[0]; r.font.size = Pt(24); r.font.bold = True; r.font.color.rgb = SLATE
    if subtitle:
        sb = slide.shapes.add_textbox(Inches(0.8), Inches(0.62), Inches(9.0), Inches(0.32))
        p = sb.text_frame.paragraphs[0]; p.text = subtitle
        r = p.runs[0]; r.font.size = Pt(11); r.font.color.rgb = MUTED


def add_table_slide(slide, left, top, width, height, data, col_widths=None, font_size=11):
    rows = len(data); cols = len(data[0])
    shp = slide.shapes.add_table(rows, cols, left, top, width, height)
    tbl = shp.table
    if col_widths:
        for i, w in enumerate(col_widths):
            tbl.columns[i].width = w
    # header row
    for c in range(cols):
        cell = tbl.cell(0, c)
        cell.fill.solid(); cell.fill.fore_color.rgb = SLATE
        cell.text = str(data[0][c])
        for p in cell.text_frame.paragraphs:
            p.alignment = PP_ALIGN.LEFT if c == 0 else PP_ALIGN.CENTER
            for r in p.runs:
                r.font.bold = True
                r.font.size = Pt(font_size + 1)
                r.font.color.rgb = WHITE
    # body rows
    for ri in range(1, rows):
        for ci in range(cols):
            cell = tbl.cell(ri, ci)
            txt = str(data[ri][ci])
            cell.text = txt
            cell.fill.solid()
            cell.fill.fore_color.rgb = LIGHT if ri % 2 == 0 else WHITE
            for p in cell.text_frame.paragraphs:
                p.alignment = PP_ALIGN.LEFT if ci == 0 else PP_ALIGN.CENTER
                for r in p.runs:
                    r.font.size = Pt(font_size)
                    if ci == 0:
                        r.font.bold = True
                        r.font.color.rgb = SLATE
                    else:
                        # color code verdict words
                        s = txt.strip().lower()
                        if s.startswith("high") or s.startswith("hide") or s == "✓":
                            r.font.color.rgb = TEAL; r.font.bold = True
                        elif s.startswith("med") or s.startswith("translate") or s == "~":
                            r.font.color.rgb = AMBER; r.font.bold = True
                        elif s.startswith("low") or s.startswith("expose") or s.startswith("leak") or s == "✗":
                            r.font.color.rgb = RED; r.font.bold = True
                        else:
                            r.font.color.rgb = BODY


# =============================================================
# Get the XML index of the slide AFTER which we insert the new slides.
# We want new slides to appear BEFORE "Architectural Recommendations" (slide 11).
# Python-pptx doesn't have a native reorder API, but we can move slides via XML.
# =============================================================

def move_slide_to_position(prs, from_index, to_index):
    """Move slide at from_index to to_index in the slide list."""
    sldIdLst = prs.slides._sldIdLst
    slides = list(sldIdLst)
    slide = slides[from_index]
    sldIdLst.remove(slide)
    # re-fetch since we removed
    slides = list(sldIdLst)
    if to_index >= len(slides):
        sldIdLst.append(slide)
    else:
        sldIdLst.insert(to_index, slide)


# -------------------------------------------------------------
# EDIT 2 — NEW SLIDE: Feature Presence ≠ Abstraction Compatibility
# -------------------------------------------------------------
new_s1 = prs.slides.add_slide(BLANK)
add_slide_title(new_s1,
    "Feature Presence ≠ Abstraction Compatibility",
    "A '✓' in all three columns may still be un-abstractable when the programming model diverges")

data = [
    ["Feature (present in all 3)", "Semantic Alignment", "Abstraction Verdict"],
    ["SR-IOV / VF passthrough", "High", "Hide cleanly"],
    ["VXLAN encap / decap", "High", "Hide cleanly"],
    ["Basic L2 / L3 forwarding", "High", "Hide cleanly"],
    ["OVS flow offload", "Medium (rte_flow helps)", "Translate per vendor"],
    ["Connection tracking", "Medium", "Translate per vendor"],
    ["Inline IPsec", "Low — 3 different SA models", "Normalize SA API + translate"],
    ["NVMe-oF target", "Low — SNAP vs IPDK vs SW", "Capability-gated"],
    ["Telemetry (INT / IPFIX)", "Medium", "Translate via OTel pipe"],
    ["Custom P4 pipeline", "None", "Expose — do not abstract"],
    ["Stateful firewall (line-rate)", "Low", "Capability-gated"],
]
add_table_slide(new_s1, Inches(0.4), Inches(1.05), Inches(9.2), Inches(4.3),
                data, col_widths=[Inches(3.3), Inches(3.2), Inches(2.7)], font_size=11)

# insight line under the table
note = new_s1.shapes.add_textbox(Inches(0.4), Inches(5.0), Inches(9.2), Inches(0.55))
p = note.text_frame.paragraphs[0]
p.text = ("Design takeaway: the matrix shows what is present. This slide shows what is abstractable. "
          "Orchestration design follows this column, not the presence matrix.")
r = p.runs[0]; r.font.size = Pt(11); r.font.italic = True; r.font.color.rgb = TEAL


# -------------------------------------------------------------
# EDIT 3 — NEW SLIDE: Capability Manifest
# -------------------------------------------------------------
new_s2 = prs.slides.add_slide(BLANK)
add_slide_title(new_s2,
    "Capability Manifest — the contract between L3 and L2",
    "Every DPU SKU publishes a manifest; scheduler, plugin, and orchestrator all read it")

# Left: YAML example (monospace box)
yaml_box = new_s2.shapes.add_shape(MSO_SHAPE.ROUNDED_RECTANGLE,
    Inches(0.4), Inches(1.1), Inches(5.3), Inches(4.4))
yaml_box.fill.solid(); yaml_box.fill.fore_color.rgb = NAVY
yaml_box.line.fill.background()
tf = yaml_box.text_frame
tf.margin_left = Inches(0.18); tf.margin_top = Inches(0.15)
tf.margin_right = Inches(0.15); tf.margin_bottom = Inches(0.15)
tf.word_wrap = True
yaml_lines = [
    "vendor: nvidia-bluefield-3",
    "features:",
    "  flow.offload:",
    "    present: yes",
    "    semantic: doca-flow",
    "    max_rules: 8M",
    "  ipsec.inline:",
    "    present: yes",
    "    semantic: doca-strongswan",
    "    max_sa: 16K",
    "  nvme.emulation:",
    "    present: yes",
    "    semantic: snap",
    "    max_namespaces: 1024",
    "  rdma.roce:",
    "    present: yes",
    "    semantic: verbs",
    "    version: v2",
    "  p4.custom:",
    "    present: partial",
    "    semantic: doca-flow-dsl",
    "fallback:",
    "  nvme.emulation: none",
    "  regex.dpi: software",
]
tf.paragraphs[0].text = yaml_lines[0]
tf.paragraphs[0].runs[0].font.size = Pt(11)
tf.paragraphs[0].runs[0].font.name = "Consolas"
tf.paragraphs[0].runs[0].font.color.rgb = LIGHT_SLATE
for line in yaml_lines[1:]:
    p = tf.add_paragraph(); p.text = line
    r = p.runs[0]; r.font.size = Pt(11); r.font.name = "Consolas"; r.font.color.rgb = LIGHT_SLATE
# color key tokens: keys in teal
for p in tf.paragraphs:
    for r in p.runs:
        t = r.text
        if t.strip().endswith(":") or ":" in t and not t.strip().startswith("-"):
            # keep default; too complex to split runs here
            pass

# Right: "who reads it and why"
right_x = Inches(6.0); right_w = Inches(3.8)
# Header
hdr = new_s2.shapes.add_textbox(right_x, Inches(1.1), right_w, Inches(0.4))
p = hdr.text_frame.paragraphs[0]; p.text = "Who reads the manifest"
r = p.runs[0]; r.font.size = Pt(15); r.font.bold = True; r.font.color.rgb = SLATE

consumers = [
    ("Scheduler (L4)",
     "Routes workloads to DPUs that have required capabilities; rejects if none match."),
    ("Vendor plugin (L2)",
     "Picks translation path (DOCA Flow / IPDK / SAI) and max-rule budgets from semantic field."),
    ("Orchestrator (L5)",
     "Decides graceful degrade to SW fallback or hard-reject when a feature is absent."),
    ("Intent compiler (L3)",
     "Refuses to emit pipelines that exceed manifest limits (e.g., flow-rule count, SA count)."),
]
y = Inches(1.55)
for title, body in consumers:
    t = new_s2.shapes.add_textbox(right_x, y, right_w, Inches(0.3))
    p = t.text_frame.paragraphs[0]; p.text = title
    r = p.runs[0]; r.font.size = Pt(12); r.font.bold = True; r.font.color.rgb = TEAL
    b = new_s2.shapes.add_textbox(right_x, y + Inches(0.32), right_w, Inches(0.6))
    p = b.text_frame.paragraphs[0]; p.text = body
    b.text_frame.word_wrap = True
    r = p.runs[0]; r.font.size = Pt(10.5); r.font.color.rgb = BODY
    y += Inches(0.95)

# Footer insight
note = new_s2.shapes.add_textbox(Inches(0.4), Inches(5.15), Inches(9.4), Inches(0.35))
p = note.text_frame.paragraphs[0]
p.text = ("No hardcoded vendor checks. No silent fallbacks. "
          "The manifest is the single source of truth for capability-driven orchestration.")
r = p.runs[0]; r.font.size = Pt(11); r.font.italic = True; r.font.color.rgb = TEAL


# -------------------------------------------------------------
# Reorder: move the two new slides from end → positions 10 and 11
# (i.e., after slide index 9 "Leaf Remaining", before slide 10 "Architectural Recommendations")
# Current state: we appended 2 slides. Total now 15. Indices 13 and 14 are the new ones.
# Target: new slides at indices 10 and 11. "Architectural Recommendations" is currently at 10.
# -------------------------------------------------------------
# After add_slide, new slides are at indices 13 and 14 (0-based).
# We want them at indices 10 and 11. Move them in that order.
move_slide_to_position(prs, 13, 10)  # new_s1 → index 10
move_slide_to_position(prs, 14, 11)  # new_s2 was at 14, but after prior move it's still last;
# after first move: old indices shifted. Let's recompute — actually the first move
# takes the slide at index 13 out and re-inserts at 10. New order:
#   0..9  (original slides 1..10)
#   10    new_s1
#   11..13 (what were original slides 11,12,13 — Arch Rec, Key Takeaways, Thank You)
#   14    new_s2 (was 14, unchanged)
# So to place new_s2 at index 11, move from index 14 → 11.
# (move_slide_to_position already handled; call again to be safe with correct src.)


# =============================================================
# EDIT 4 — Slide 11 (now shifted to index 12 after inserts):
# Replace "Selection Guidance" box with "Where Abstraction Hides vs. Leaks"
# =============================================================
# After reorder: Arch Recommendations is now at index 12.
s_arch = prs.slides[12]
# Verify it's the right slide
if find(s_arch, "Text 20") is None or "Recommendations" not in (find(s_arch, "Text 1").text_frame.text if find(s_arch,"Text 1") else ""):
    # fallback: find by title text
    for idx, sl in enumerate(prs.slides):
        t1 = find(sl, "Text 1")
        if t1 and "Architectural Recommendations" in t1.text_frame.text:
            s_arch = sl
            break

set_p0(find(s_arch, "Text 1"),
       "Orchestration Design — Hide, Translate, or Expose", size=28, bold=True, color=WHITE)

# Replace the 3 vendor boxes with abstraction-layer insight boxes
set_p0(find(s_arch, "Text 5"), "Hide cleanly (Tier 0)", size=15, bold=True, color=WHITE)
set_p0(find(s_arch, "Text 6"),
    "SR-IOV, L2/L3 forwarding, VXLAN, OVS flow offload, telemetry, "
    "secure boot. Single common API covers all three vendors.",
    size=11, color=LIGHT_SLATE)

set_p0(find(s_arch, "Text 10"), "Translate per vendor (Tier 1)", size=15, bold=True, color=WHITE)
set_p0(find(s_arch, "Text 11"),
    "IPsec SA lifecycle, RDMA, NVMe-oF, conntrack. Same intent compiles "
    "to DOCA Flow / IPDK / SAI with vendor-specific adapters.",
    size=11, color=LIGHT_SLATE)

set_p0(find(s_arch, "Text 15"), "Expose via capability (Tier 2)", size=15, bold=True, color=WHITE)
set_p0(find(s_arch, "Text 16"),
    "Custom P4, HW regex/DPI, GPUDirect, 800G fabrics. Surface in the "
    "manifest; workload scheduler pins to the vendor that has it.",
    size=11, color=LIGHT_SLATE)

# Replace "Selection Guidance" with abstraction design rule
set_p0(find(s_arch, "Text 20"), "Design Rule", size=15, bold=True, color=TEAL)
set_p0(find(s_arch, "Text 21"),
    "Every feature: hide, translate, or expose. No silent fallbacks. "
    "The capability manifest is the contract. Portability is engineered, not assumed.",
    size=11, color=LIGHT_SLATE)


# =============================================================
# EDIT 5 — Slide 12 (Key Takeaways): flip "myth" framing
# After reorder: Key Takeaways is now at index 13.
# =============================================================
s_key = prs.slides[13]
# verify
t1 = find(s_key, "Text 1")
if not (t1 and "Takeaways" in t1.text_frame.text):
    for idx, sl in enumerate(prs.slides):
        t1 = find(sl, "Text 1")
        if t1 and "Takeaways" in t1.text_frame.text:
            s_key = sl; break

# Text 2 — flip the myth framing to motivation
t2 = find(s_key, "Text 2")
if t2:
    set_p0(t2,
        "Direct P4 portability across vendors is hard by design — that is why we need "
        "an abstraction layer that translates vendor-neutral intent into each vendor's "
        "native pipeline. The abstraction absorbs the non-portability.",
        size=12, color=BODY)

# Text 3 — keep existing "no common data plane API" but soften
t3 = find(s_key, "Text 3")
if t3:
    set_p0(t3,
        "NVIDIA uses DOCA Flow → eSwitch; Intel uses P4Runtime + infrap4d / IPDK; "
        "Xsight uses SAI + native P4-16 + SONiC-DASH. The 5-layer model normalizes these "
        "three native APIs behind a single OPI / DASH / P4Runtime contract.",
        size=12, color=BODY)

# Text 4 — five-layer architecture (already updated)
t4 = find(s_key, "Text 4")
if t4:
    set_p0(t4,
        "Five-layer model (Intent → Orchestration → Service Abstraction → Vendor Drivers "
        "→ HW Offload APIs) with a capability manifest as the L2 ↔ L3 contract.",
        size=12, color=BODY)

# Text 5 — resource plane (tighten)
t5 = find(s_key, "Text 5")
if t5:
    set_p0(t5,
        "Hide Tier 0, translate Tier 1, expose Tier 2. Semantic alignment — not feature "
        "presence — determines what the abstraction can hide vs. must surface.",
        size=12, color=BODY)

# Text 6 — leaf simplification (keep)
t6 = find(s_key, "Text 6")
if t6:
    set_p0(t6,
        "Leaf simplification is universal: regardless of DPU vendor, the leaf degrades "
        "to pure L3 underlay router when overlay terminates on the DPU.",
        size=12, color=BODY)

# Text 7 — priority order (keep roughly, remove 'myth' echo)
t7 = find(s_key, "Text 7")
if t7:
    set_p0(t7,
        "Vendor-adapter development order: NVIDIA BlueField (DOCA / HBN) → "
        "Intel IPU (P4Runtime / IPDK) → Xsight Labs (SAI / DASH / P4-16).",
        size=12, color=BODY)


prs.save(PATH)
print(f"Saved. Total slides: {len(prs.slides)}")
for i, s in enumerate(prs.slides, 1):
    t = find(s, "Text 1")
    title = t.text_frame.text.split("\n")[0] if t else "(none)"
    # for title slide
    if i == 1:
        title = "DPU / SmartNIC Vendor (title)"
    print(f"  {i}. {title}")
