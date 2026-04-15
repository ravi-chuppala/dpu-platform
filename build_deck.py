#!/usr/bin/env python3
"""Build DPU vendor comparison slide deck."""
from pptx import Presentation
from pptx.util import Inches, Pt, Emu
from pptx.dml.color import RGBColor
from pptx.enum.shapes import MSO_SHAPE
from pptx.enum.text import PP_ALIGN

# Colors
NAVY = RGBColor(0x0B, 0x2B, 0x5C)
ACCENT = RGBColor(0x1F, 0x77, 0xB4)
GREEN = RGBColor(0x2E, 0x8B, 0x57)
RED = RGBColor(0xB2, 0x22, 0x22)
AMBER = RGBColor(0xDA, 0xA5, 0x20)
GREY = RGBColor(0x55, 0x55, 0x55)
LIGHT = RGBColor(0xF2, 0xF2, 0xF2)
WHITE = RGBColor(0xFF, 0xFF, 0xFF)

prs = Presentation()
prs.slide_width = Inches(13.333)
prs.slide_height = Inches(7.5)

BLANK = prs.slide_layouts[6]


def add_title_bar(slide, text, subtitle=None):
    bar = slide.shapes.add_shape(MSO_SHAPE.RECTANGLE, 0, 0, prs.slide_width, Inches(0.9))
    bar.fill.solid(); bar.fill.fore_color.rgb = NAVY
    bar.line.fill.background()
    tf = bar.text_frame; tf.margin_left = Inches(0.4); tf.margin_top = Inches(0.15)
    p = tf.paragraphs[0]; p.text = text
    p.runs[0].font.size = Pt(26); p.runs[0].font.bold = True
    p.runs[0].font.color.rgb = WHITE
    if subtitle:
        p2 = tf.add_paragraph(); p2.text = subtitle
        p2.runs[0].font.size = Pt(13); p2.runs[0].font.color.rgb = RGBColor(0xCF, 0xE2, 0xF3)


def add_textbox(slide, left, top, width, height, text, size=14, bold=False, color=GREY, align=None):
    tb = slide.shapes.add_textbox(left, top, width, height)
    tf = tb.text_frame; tf.word_wrap = True
    lines = text.split("\n") if isinstance(text, str) else text
    for i, line in enumerate(lines):
        p = tf.paragraphs[0] if i == 0 else tf.add_paragraph()
        p.text = line
        if align: p.alignment = align
        for r in p.runs:
            r.font.size = Pt(size); r.font.bold = bold; r.font.color.rgb = color
    return tb


def add_table(slide, left, top, width, height, data, header_fill=NAVY,
              header_color=WHITE, first_col_bold=True, font_size=11):
    rows = len(data); cols = len(data[0])
    tbl_shape = slide.shapes.add_table(rows, cols, left, top, width, height)
    tbl = tbl_shape.table
    for c in range(cols):
        cell = tbl.cell(0, c)
        cell.fill.solid(); cell.fill.fore_color.rgb = header_fill
        cell.text = str(data[0][c])
        for p in cell.text_frame.paragraphs:
            p.alignment = PP_ALIGN.CENTER
            for r in p.runs:
                r.font.bold = True; r.font.size = Pt(font_size + 1); r.font.color.rgb = header_color
    for r_i in range(1, rows):
        for c_i in range(cols):
            cell = tbl.cell(r_i, c_i)
            val = data[r_i][c_i]
            cell.text = str(val)
            if r_i % 2 == 0:
                cell.fill.solid(); cell.fill.fore_color.rgb = LIGHT
            else:
                cell.fill.solid(); cell.fill.fore_color.rgb = WHITE
            for p in cell.text_frame.paragraphs:
                p.alignment = PP_ALIGN.CENTER if c_i > 0 else PP_ALIGN.LEFT
                for run in p.runs:
                    run.font.size = Pt(font_size)
                    if c_i == 0 and first_col_bold:
                        run.font.bold = True; run.font.color.rgb = NAVY
                    else:
                        # color code Yes/No/Partial
                        s = str(val).strip()
                        if s.startswith("Yes") or s == "✅":
                            run.font.color.rgb = GREEN; run.font.bold = True
                        elif s.startswith("No") or s == "❌":
                            run.font.color.rgb = RED; run.font.bold = True
                        elif s.startswith("Partial") or s.startswith("Limited") or s.startswith("Roadmap") or s == "◐":
                            run.font.color.rgb = AMBER; run.font.bold = True
                        else:
                            run.font.color.rgb = GREY
    return tbl


def add_footer(slide, n, total):
    add_textbox(slide, Inches(0.3), Inches(7.15), Inches(6), Inches(0.3),
                "DPU Vendor Comparison  |  NVIDIA BlueField · Intel IPU · Xsight Labs",
                size=9, color=GREY)
    add_textbox(slide, Inches(12.3), Inches(7.15), Inches(1), Inches(0.3),
                f"{n} / {total}", size=9, color=GREY, align=PP_ALIGN.RIGHT)


# ============================================================
# SLIDE 1 — Title
# ============================================================
s = prs.slides.add_slide(BLANK)
bg = s.shapes.add_shape(MSO_SHAPE.RECTANGLE, 0, 0, prs.slide_width, prs.slide_height)
bg.fill.solid(); bg.fill.fore_color.rgb = NAVY; bg.line.fill.background()

accent = s.shapes.add_shape(MSO_SHAPE.RECTANGLE, 0, Inches(4.2), prs.slide_width, Inches(0.08))
accent.fill.solid(); accent.fill.fore_color.rgb = ACCENT; accent.line.fill.background()

add_textbox(s, Inches(0.8), Inches(2.2), Inches(12), Inches(1.2),
            "DPU Vendor Feature Comparison", size=44, bold=True, color=WHITE)
add_textbox(s, Inches(0.8), Inches(3.2), Inches(12), Inches(0.8),
            "NVIDIA BlueField  ·  Intel IPU  ·  Xsight Labs",
            size=24, color=RGBColor(0xCF, 0xE2, 0xF3))
add_textbox(s, Inches(0.8), Inches(4.5), Inches(12), Inches(2),
            "Feature matrix · Common vs vendor-specific capabilities · "
            "Hardware offload interfaces · Orchestration strategy",
            size=16, color=RGBColor(0xCF, 0xE2, 0xF3))
add_textbox(s, Inches(0.8), Inches(6.7), Inches(12), Inches(0.4),
            "Prepared: 2026-04-14", size=12, color=RGBColor(0xAA, 0xBB, 0xCC))

# ============================================================
# SLIDE 2 — Agenda
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Agenda")
items = [
    "1.  Why DPUs — the offload opportunity",
    "2.  Vendor snapshots: BlueField, Intel IPU, Xsight Labs",
    "3.  Hardware offload interfaces per vendor",
    "4.  Feature matrix — who supports what",
    "5.  Common (intersection) features across all three",
    "6.  Vendor-specific differentiators",
    "7.  Common orchestration & abstraction model (5-layer)",
    "8.  Phased adoption plan",
    "9.  Recommendations & next steps",
]
add_textbox(s, Inches(1), Inches(1.3), Inches(11), Inches(5.5),
            "\n\n".join(items), size=20, color=NAVY)
add_footer(s, 2, 14)

# ============================================================
# SLIDE 3 — Why DPUs
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Why DPUs", "Offloading infrastructure work from host CPU to dedicated silicon")
bullets = [
    "• Free host CPU cycles — networking, storage, security consume 20–30% of server cores",
    "• Line-rate performance — 200G / 400G / 800G with deterministic latency",
    "• Isolation & zero trust — infra plane runs on DPU, separated from tenant workloads",
    "• Programmability — P4, eBPF, DOCA/IPDK enable custom pipelines",
    "• Consolidation — NIC + storage + security + telemetry in one device",
    "• Cloud-native fit — SR-IOV, virtio emulation, Kubernetes CNI integration",
]
add_textbox(s, Inches(0.8), Inches(1.3), Inches(12), Inches(5),
            "\n\n".join(bullets), size=18, color=NAVY)
add_footer(s, 3, 14)

# ============================================================
# SLIDE 4 — Vendor snapshot table
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Vendor Snapshots", "Silicon, line-rate, SDK, programmability model")
data = [
    ["Dimension", "NVIDIA BlueField", "Intel IPU", "Xsight Labs"],
    ["Flagship SKU", "BF-2 / BF-3", "Mount Evans (E2000) / E2100", "E1-Series (X-Silicon)"],
    ["Compute", "Arm A72/A78 · 8–16 cores", "Arm Neoverse N1 · 16 cores", "Arm Neoverse + prog. pipeline"],
    ["Line rate", "200G / 400G", "200G", "800G-class (switch-grade)"],
    ["Datapath", "ConnectX NIC + eSwitch", "FXP programmable pipeline", "Fully P4-programmable"],
    ["Primary SDK", "DOCA (DPDK/SPDK/rdma-core)", "IPDK + MEV-TS (P4Runtime)", "SAI + P4 + SONiC-DASH"],
    ["Virtualization", "SR-IOV, SF, SNAP", "SR-IOV, IDPF", "SR-IOV via SAI"],
    ["Ecosystem strength", "Mature SW, broad adoption", "P4 + upstream Linux", "Switch-grade + DASH"],
]
add_table(s, Inches(0.4), Inches(1.2), Inches(12.5), Inches(5.5), data, font_size=12)
add_footer(s, 4, 14)

# ============================================================
# SLIDE 5 — Hardware offload interfaces
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Hardware Offload Interfaces", "How each vendor exposes silicon to software")
data = [
    ["Interface", "BlueField", "Intel IPU", "Xsight"],
    ["DOCA Flow / Libs", "Yes — primary", "No", "No"],
    ["IPDK / P4Runtime", "Limited", "Yes — primary", "Yes — primary"],
    ["SAI / SONiC-DASH", "Roadmap", "Yes", "Yes — primary"],
    ["DPDK rte_flow", "Yes", "Yes", "Yes"],
    ["Linux tc-flower", "Yes (mlx5)", "Yes (idpf)", "Yes"],
    ["eBPF / XDP offload", "Yes", "Partial", "Limited"],
    ["RDMA verbs (rdma-core)", "Yes — native", "Yes", "Roadmap"],
    ["SPDK / NVMe-oF", "Yes — SNAP", "Yes", "Limited"],
    ["OVS offload (ASAP²/equiv)", "Yes", "Yes", "Yes (SAI)"],
]
add_table(s, Inches(0.6), Inches(1.15), Inches(12.1), Inches(5.7), data, font_size=12)
add_footer(s, 5, 14)

# ============================================================
# SLIDE 6 — Feature matrix part 1 (Networking + Storage)
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Feature Matrix — Networking & Storage", "Yes / No / Partial per vendor")
data = [
    ["Feature", "BlueField", "Intel IPU", "Xsight"],
    ["OVS flow offload", "Yes", "Yes", "Yes"],
    ["P4 programmable pipeline", "Partial", "Yes", "Yes"],
    ["eBPF / XDP offload", "Yes", "Partial", "Limited"],
    ["SR-IOV", "Yes", "Yes", "Yes"],
    ["Virtio-net emulation", "Yes", "Yes", "Partial"],
    ["Virtio-blk / NVMe emulation (SNAP-like)", "Yes", "Yes", "No"],
    ["RDMA / RoCE v2", "Yes", "Yes", "Roadmap"],
    ["NVMe-oF target offload", "Yes", "Yes", "Limited"],
    ["Storage encryption (AES-XTS)", "Yes", "Yes", "Partial"],
    ["Congestion control (DCQCN/HPCC)", "Yes", "Yes", "Partial"],
]
add_table(s, Inches(0.4), Inches(1.15), Inches(12.5), Inches(5.9), data, font_size=12)
add_footer(s, 6, 14)

# ============================================================
# SLIDE 7 — Feature matrix part 2 (Security, Telemetry, Programmability)
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Feature Matrix — Security, Telemetry & Platform", "Yes / No / Partial per vendor")
data = [
    ["Feature", "BlueField", "Intel IPU", "Xsight"],
    ["Inline IPsec crypto offload", "Yes", "Yes", "Yes"],
    ["Inline TLS termination", "Yes", "Yes", "Partial"],
    ["Regex / deep packet inspection (HW)", "Yes", "No", "No"],
    ["Stateful connection tracking offload", "Yes", "Yes", "Yes"],
    ["DDoS scrubbing (pipeline)", "Partial", "Yes", "Yes"],
    ["INT / in-band telemetry", "Yes", "Yes", "Yes"],
    ["IPFIX / sFlow", "Yes", "Yes", "Yes"],
    ["Secure boot + attestation (RoT)", "Yes", "Yes", "Yes"],
    ["GPU Direct / accelerator integration", "Yes", "No", "No"],
    ["800G line-rate", "No (up to 400G)", "No", "Yes"],
]
add_table(s, Inches(0.4), Inches(1.15), Inches(12.5), Inches(5.9), data, font_size=12)
add_footer(s, 7, 14)

# ============================================================
# SLIDE 8 — Common features (intersection)
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Common Features — Supported by ALL Three",
              "Safe baseline for portable orchestration")
common = [
    "✓  SR-IOV + basic virtio-net emulation",
    "✓  OVS / flow offload via rte_flow + tc-flower",
    "✓  Inline IPsec crypto offload",
    "✓  Stateful connection tracking",
    "✓  Telemetry: INT, IPFIX, sFlow",
    "✓  Secure boot + remote attestation (root of trust)",
    "✓  OVS-class L2/L3 forwarding, ACLs, NAT",
    "✓  Linux-standard control (netlink, tc, ethtool)",
]
add_textbox(s, Inches(0.8), Inches(1.25), Inches(7.8), Inches(5.5),
            "\n\n".join(common), size=18, color=GREEN, bold=True)

note = (
    "Design principle:\n\n"
    "Phase-1 orchestration uses ONLY these features.\n\n"
    "Anything outside this set must be behind a capability flag "
    "with a software fallback declared in the manifest."
)
box = s.shapes.add_shape(MSO_SHAPE.ROUNDED_RECTANGLE,
                          Inches(9.0), Inches(1.25), Inches(3.9), Inches(5.3))
box.fill.solid(); box.fill.fore_color.rgb = LIGHT
box.line.color.rgb = ACCENT
tf = box.text_frame; tf.word_wrap = True; tf.margin_left = Inches(0.2); tf.margin_top = Inches(0.2)
p = tf.paragraphs[0]; p.text = note
for r in p.runs:
    r.font.size = Pt(14); r.font.color.rgb = NAVY
add_footer(s, 8, 14)

# ============================================================
# SLIDE 9 — Vendor-specific differentiators
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Vendor-Specific Differentiators", "Unique strengths — opt-in per workload")

def vendor_box(left, title, color, items):
    hdr = s.shapes.add_shape(MSO_SHAPE.RECTANGLE, left, Inches(1.2), Inches(4.1), Inches(0.55))
    hdr.fill.solid(); hdr.fill.fore_color.rgb = color; hdr.line.fill.background()
    tf = hdr.text_frame; tf.margin_left = Inches(0.2); tf.margin_top = Inches(0.08)
    tf.paragraphs[0].text = title
    r = tf.paragraphs[0].runs[0]; r.font.bold = True; r.font.size = Pt(16); r.font.color.rgb = WHITE
    body = s.shapes.add_shape(MSO_SHAPE.RECTANGLE, left, Inches(1.75), Inches(4.1), Inches(5.2))
    body.fill.solid(); body.fill.fore_color.rgb = LIGHT; body.line.color.rgb = color
    tf = body.text_frame; tf.word_wrap = True; tf.margin_left = Inches(0.2); tf.margin_top = Inches(0.2)
    for i, it in enumerate(items):
        p = tf.paragraphs[0] if i == 0 else tf.add_paragraph()
        p.text = f"• {it}"; p.space_after = Pt(8)
        for run in p.runs:
            run.font.size = Pt(13); run.font.color.rgb = NAVY

vendor_box(Inches(0.3), "NVIDIA BlueField", NAVY, [
    "DOCA ecosystem — broadest SW stack",
    "SNAP: NVMe / virtio-blk emulation",
    "Hardware regex / DPI engine",
    "GPUDirect + AI-fabric integration",
    "Mature RoCE / RDMA",
    "BlueField-as-app-server mode",
    "400G today, 800G on roadmap",
])
vendor_box(Inches(4.6), "Intel IPU", ACCENT, [
    "Full P4-16 programmability on FXP",
    "IDPF — upstream Linux driver",
    "Tight Xeon + QAT integration",
    "Strong LAN + RDMA combo",
    "Open IPDK / OPI leadership",
    "Cloud-hyperscaler co-designs",
    "Deterministic packet pipeline",
])
vendor_box(Inches(8.9), "Xsight Labs", GREEN, [
    "Switch-class 800G throughput",
    "SONiC-DASH native",
    "Highest P4 flexibility + radix",
    "Best fit for east-west fabrics",
    "Open ecosystem (SAI + SONiC)",
    "Lower per-port cost at scale",
    "Newer — SW ecosystem maturing",
])
add_footer(s, 9, 14)

# ============================================================
# SLIDE 10 — Quick decision matrix (when to pick which)
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "When to Pick Which Vendor", "Workload-driven selection")
data = [
    ["Workload / Use case", "Best fit", "Why"],
    ["AI / GPU cluster fabric", "BlueField", "GPUDirect, RoCE maturity, DOCA AI libs"],
    ["Storage target (NVMe-oF)", "BlueField / Intel", "SNAP (BF), SPDK offload (both)"],
    ["Telco UPF / 5G data plane", "Intel IPU", "P4 flexibility + upstream IDPF"],
    ["Hyperscale east-west fabric", "Xsight", "800G, DASH, P4 radix"],
    ["Security / DPI appliance", "BlueField", "HW regex, DOCA DPI"],
    ["Cloud SmartNIC baseline", "Intel IPU", "Open IPDK, hyperscaler proven"],
    ["Multi-tenant VPC gateway", "Any (via DASH)", "All three implement DASH"],
]
add_table(s, Inches(0.4), Inches(1.2), Inches(12.5), Inches(5.5), data, font_size=12)
add_footer(s, 10, 14)

# ============================================================
# SLIDE 11 — 5-Layer orchestration model
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Common Orchestration — 5-Layer Model", "Intent → Hardware, vendor-neutral")

layers = [
    ("L5  Intent Layer", "Declarative CRDs — NetworkPolicy, StoragePolicy, SecurityPolicy, TelemetryPolicy", NAVY),
    ("L4  Orchestration & Policy", "Capability-aware scheduler · inventory · lifecycle · reconciler (K8s / Nephio)", ACCENT),
    ("L3  Service Abstraction Layer", "OPI gRPC · SONiC-DASH · P4Runtime · capability manifest · intent compiler", GREEN),
    ("L2  Vendor Driver / Plugin", "DOCA plugin  |  IPDK plugin  |  SAI/DASH plugin   (DaemonSets)", AMBER),
    ("L1  Hardware Offload APIs", "rte_flow · tc-flower · P4 pipeline · RDMA verbs · NVMe queues · crypto · eSwitch", GREY),
]
top = Inches(1.2); h = Inches(1.05); gap = Inches(0.1)
for i, (title, body, color) in enumerate(layers):
    y = top + (h + gap) * i
    box = s.shapes.add_shape(MSO_SHAPE.ROUNDED_RECTANGLE, Inches(0.6), y, Inches(12.1), h)
    box.fill.solid(); box.fill.fore_color.rgb = color; box.line.fill.background()
    tf = box.text_frame; tf.word_wrap = True; tf.margin_left = Inches(0.3); tf.margin_top = Inches(0.12)
    p = tf.paragraphs[0]; p.text = title
    p.runs[0].font.bold = True; p.runs[0].font.size = Pt(16); p.runs[0].font.color.rgb = WHITE
    p2 = tf.add_paragraph(); p2.text = body
    p2.runs[0].font.size = Pt(12); p2.runs[0].font.color.rgb = WHITE
add_footer(s, 11, 14)

# ============================================================
# SLIDE 12 — Abstraction mapping table
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Abstraction → Vendor Mapping",
              "How the same intent compiles to each vendor")
data = [
    ["Service (L3 API)", "BlueField (L2)", "Intel IPU (L2)", "Xsight (L2)"],
    ["Flow / Forwarding", "DOCA Flow + OVS", "IPDK P4Runtime", "SAI + DASH"],
    ["EVPN / VRF", "DOCA + FRR", "IPDK + FRR", "SONiC / FRR"],
    ["IPsec SA mgmt", "DOCA IPsec + strongSwan", "IPDK IPsec", "P4 pipeline + KMS"],
    ["TLS termination", "DOCA kTLS", "IPDK inline TLS", "SW fallback"],
    ["NVMe-oF target", "SNAP + SPDK", "IPDK storage + SPDK", "SW target"],
    ["Telemetry (INT)", "DOCA Telemetry", "IPDK INT", "P4 INT native"],
    ["Secure boot / attest", "DOCA BMC + DICE", "Intel RoT", "Xsight RoT"],
]
add_table(s, Inches(0.3), Inches(1.2), Inches(12.7), Inches(5.6), data, font_size=11)
add_footer(s, 12, 14)

# ============================================================
# SLIDE 13 — Phased adoption
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Phased Adoption Plan", "De-risked rollout — common features first")
data = [
    ["Phase", "Timeline", "Scope", "Deliverable"],
    ["P1 — Baseline parity", "0–3 months",
     "Common features only: SR-IOV, OVS offload, IPsec, telemetry",
     "Portable CNI + IPsec gateway PoC on all 3 vendors"],
    ["P2 — Abstraction layer", "3–6 months",
     "Adopt OPI gRPC + DASH; build DOCA/IPDK/SAI plugins",
     "L3 SAL live; capability manifest; RDMA on BF+Intel"],
    ["P3 — Storage + security", "6–9 months",
     "NVMe-oF via SPDK; inline TLS; conntrack; DDoS",
     "Storage service on BF/Intel; SW fallback on Xsight"],
    ["P4 — Programmable datapath", "9–12 months",
     "Author in P4-16; compile to all targets; INT telemetry",
     "Portable P4 pipelines; unified observability"],
    ["P5 — Differentiation", "12 mo+",
     "Opt-in HW: BF regex/DPI, Xsight 800G, Intel QAT chaining",
     "Capability-gated features; workload-class scheduling"],
]
add_table(s, Inches(0.25), Inches(1.15), Inches(12.85), Inches(5.7), data, font_size=11)
add_footer(s, 13, 14)

# ============================================================
# SLIDE 14 — Recommendations / next steps
# ============================================================
s = prs.slides.add_slide(BLANK)
add_title_bar(s, "Recommendations & Next Steps")
recs = [
    "1.  Adopt OPI (Open Programmable Infrastructure) as the L3 contract — all three vendors align here.",
    "2.  Standardize on SONiC-DASH + P4Runtime for flows; avoid DOCA-Flow-only code in shared paths.",
    "3.  Build a capability manifest per DPU SKU; make the scheduler capability-aware from day one.",
    "4.  Start with the common-feature baseline (Phase 1) — prove portability before chasing differentiation.",
    "5.  Treat vendor plugins as replaceable DaemonSets — never couple orchestrator to a vendor SDK.",
    "6.  Define a SW-fallback rule for every HW offload; reject or degrade — never silently fail.",
    "7.  Decide DPU mode (separated vs embedded) uniformly across vendors before rollout.",
    "8.  Stand up cross-vendor CI: same intent, same tests, three hardware targets.",
]
add_textbox(s, Inches(0.6), Inches(1.25), Inches(12.2), Inches(5.8),
            "\n\n".join(recs), size=15, color=NAVY)
add_footer(s, 14, 14)

out = "/home/ravi/DPU-feature-comparison/DPU_Vendor_Comparison.pptx"
prs.save(out)
print(f"Saved: {out}")
