import re
from pathlib import Path

from docx import Document
from docx.enum.table import WD_CELL_VERTICAL_ALIGNMENT, WD_TABLE_ALIGNMENT
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Inches, Pt, RGBColor

SOURCE = Path('/Users/vladimirzharkin/Documents/Wrapper/docs/ai-mentor-architecture-for-client.md')
OUT = Path('Архитектура AI-наставника.docx')

BLUE = '2E74B5'
DARK_BLUE = '1F4D78'
INK = '1F2933'
MUTED = '667085'
LIGHT = 'F2F4F7'
CODE_BG = '202A36'

def set_font(run, size=11, color=INK, bold=None, italic=None, name='Calibri'):
    run.font.name = name
    run._element.rPr.rFonts.set(qn('w:ascii'), name)
    run._element.rPr.rFonts.set(qn('w:hAnsi'), name)
    run.font.size = Pt(size)
    run.font.color.rgb = RGBColor.from_string(color)
    if bold is not None:
        run.bold = bold
    if italic is not None:
        run.italic = italic

def shade(cell, color):
    tc_pr = cell._tc.get_or_add_tcPr()
    shd = OxmlElement('w:shd')
    shd.set(qn('w:fill'), color)
    tc_pr.append(shd)

def set_cell_width(cell, dxa):
    tc_pr = cell._tc.get_or_add_tcPr()
    tc_w = tc_pr.find(qn('w:tcW'))
    if tc_w is None:
        tc_w = OxmlElement('w:tcW')
        tc_pr.append(tc_w)
    tc_w.set(qn('w:w'), str(dxa))
    tc_w.set(qn('w:type'), 'dxa')

def set_cell_margins(cell, top=80, start=120, bottom=80, end=120):
    tc_pr = cell._tc.get_or_add_tcPr()
    margins = tc_pr.first_child_found_in('w:tcMar')
    if margins is None:
        margins = OxmlElement('w:tcMar')
        tc_pr.append(margins)
    for side, value in [('top', top), ('start', start), ('bottom', bottom), ('end', end)]:
        node = margins.find(qn(f'w:{side}'))
        if node is None:
            node = OxmlElement(f'w:{side}')
            margins.append(node)
        node.set(qn('w:w'), str(value))
        node.set(qn('w:type'), 'dxa')

def fixed_table(table, widths):
    table.autofit = False
    table.alignment = WD_TABLE_ALIGNMENT.LEFT
    tbl_pr = table._tbl.tblPr
    tbl_w = tbl_pr.first_child_found_in('w:tblW')
    if tbl_w is not None:
        tbl_w.set(qn('w:w'), str(sum(widths)))
        tbl_w.set(qn('w:type'), 'dxa')
    indent = OxmlElement('w:tblInd')
    indent.set(qn('w:w'), '120')
    indent.set(qn('w:type'), 'dxa')
    tbl_pr.append(indent)
    for ix, col in enumerate(table._tbl.tblGrid.gridCol_lst):
        col.set(qn('w:w'), str(widths[ix]))
    for row in table.rows:
        for ix, cell in enumerate(row.cells):
            set_cell_width(cell, widths[ix])
            set_cell_margins(cell)
            cell.vertical_alignment = WD_CELL_VERTICAL_ALIGNMENT.TOP

def add_inline_markdown(paragraph, text, size=11, color=INK):
    parts = re.split(r'(\*\*.*?\*\*|`.*?`)', text)
    for part in parts:
        if not part:
            continue
        if part.startswith('**') and part.endswith('**'):
            set_font(paragraph.add_run(part[2:-2]), size=size, color=color, bold=True)
        elif part.startswith('`') and part.endswith('`'):
            set_font(paragraph.add_run(part[1:-1]), size=size, color=color, name='Courier New')
        else:
            set_font(paragraph.add_run(part), size=size, color=color)

def add_body(doc, text):
    p = doc.add_paragraph()
    p.paragraph_format.space_after = Pt(6)
    p.paragraph_format.line_spacing = 1.10
    add_inline_markdown(p, text)

def add_list(doc, text, ordered=False):
    p = doc.add_paragraph(style='List Number' if ordered else 'List Bullet')
    p.paragraph_format.space_after = Pt(4)
    p.paragraph_format.line_spacing = 1.167
    add_inline_markdown(p, text)

def add_heading(doc, level, text):
    if level == 1:
        p = doc.add_paragraph()
        p.paragraph_format.space_before = Pt(8)
        p.paragraph_format.space_after = Pt(5)
        set_font(p.add_run(text), size=24, color=INK, bold=True)
    else:
        p = doc.add_paragraph(style=f'Heading {min(level - 1, 3)}')
        p.paragraph_format.keep_with_next = True
        size = {2: 16, 3: 13, 4: 12}.get(level, 12)
        color = BLUE if level in (2, 3) else DARK_BLUE
        set_font(p.add_run(text), size=size, color=color, bold=True)

def parse_table(lines):
    rows = []
    for line in lines:
        stripped = line.strip().strip('|')
        if not stripped or re.fullmatch(r'[:\-\s|]+', stripped):
            continue
        rows.append([cell.strip() for cell in stripped.split('|')])
    return rows

def add_table(doc, rows):
    if not rows:
        return
    cols = max(len(r) for r in rows)
    widths = [9360 // cols] * cols
    widths[-1] += 9360 - sum(widths)
    table = doc.add_table(rows=1, cols=cols)
    fixed_table(table, widths)
    for ri, row_data in enumerate(rows):
        row = table.rows[0] if ri == 0 else table.add_row()
        for ci in range(cols):
            cell = row.cells[ci]
            text = row_data[ci] if ci < len(row_data) else ''
            p = cell.paragraphs[0]
            p.paragraph_format.space_after = Pt(0)
            if ri == 0:
                shade(cell, LIGHT)
                add_inline_markdown(p, text, size=9.5, color=INK)
                for run in p.runs: run.bold = True
            else:
                add_inline_markdown(p, text, size=9.5, color=INK)
    doc.add_paragraph().paragraph_format.space_after = Pt(3)

def add_code_block(doc, lines, language=''):
    label = 'Архитектурная схема (Mermaid)' if language == 'mermaid' else 'Технический фрагмент'
    p = doc.add_paragraph()
    p.paragraph_format.space_before = Pt(5)
    p.paragraph_format.space_after = Pt(3)
    set_font(p.add_run(label), size=9.5, color=MUTED, bold=True)
    table = doc.add_table(rows=1, cols=1)
    fixed_table(table, [9360])
    cell = table.cell(0, 0)
    shade(cell, CODE_BG)
    p = cell.paragraphs[0]
    p.paragraph_format.space_after = Pt(0)
    p.paragraph_format.line_spacing = 1.05
    set_font(p.add_run('\n'.join(lines)), size=8.5, color='F5F7FA', name='Courier New')
    doc.add_paragraph().paragraph_format.space_after = Pt(3)

doc = Document()
section = doc.sections[0]
section.top_margin = Inches(1)
section.bottom_margin = Inches(1)
section.left_margin = Inches(1)
section.right_margin = Inches(1)
section.header_distance = Inches(0.492)
section.footer_distance = Inches(0.492)

normal = doc.styles['Normal']
normal.font.name = 'Calibri'
normal._element.rPr.rFonts.set(qn('w:ascii'), 'Calibri')
normal._element.rPr.rFonts.set(qn('w:hAnsi'), 'Calibri')
normal.font.size = Pt(11)
normal.font.color.rgb = RGBColor.from_string(INK)
normal.paragraph_format.space_after = Pt(6)
normal.paragraph_format.line_spacing = 1.10
for name, size, color, before, after in [('Heading 1',16,BLUE,12,8), ('Heading 2',13,BLUE,10,6), ('Heading 3',12,DARK_BLUE,8,4)]:
    style = doc.styles[name]
    style.font.name = 'Calibri'
    style._element.rPr.rFonts.set(qn('w:ascii'), 'Calibri')
    style._element.rPr.rFonts.set(qn('w:hAnsi'), 'Calibri')
    style.font.size = Pt(size)
    style.font.color.rgb = RGBColor.from_string(color)
    style.font.bold = True
    style.paragraph_format.space_before = Pt(before)
    style.paragraph_format.space_after = Pt(after)

header = section.header.paragraphs[0]
header.alignment = WD_ALIGN_PARAGRAPH.RIGHT
set_font(header.add_run('AI-наставник | архитектурный план'), size=8.5, color=MUTED)
footer = section.footer.paragraphs[0]
footer.alignment = WD_ALIGN_PARAGRAPH.RIGHT
set_font(footer.add_run('Архитектура AI-наставника'), size=8.5, color=MUTED)

lines = SOURCE.read_text(encoding='utf-8').splitlines()
i = 0
first_title = True
while i < len(lines):
    line = lines[i]
    stripped = line.strip()
    if not stripped:
        i += 1
        continue
    if stripped.startswith('```'):
        language = stripped[3:].strip()
        block = []
        i += 1
        while i < len(lines) and not lines[i].strip().startswith('```'):
            block.append(lines[i])
            i += 1
        add_code_block(doc, block, language)
        i += 1
        continue
    if stripped.startswith('|') and '|' in stripped[1:]:
        table_lines = []
        while i < len(lines) and lines[i].strip().startswith('|'):
            table_lines.append(lines[i])
            i += 1
        add_table(doc, parse_table(table_lines))
        continue
    match = re.match(r'^(#{1,4})\s+(.+)$', stripped)
    if match:
        level = len(match.group(1))
        text = match.group(2)
        if first_title and level == 1:
            p = doc.add_paragraph()
            p.paragraph_format.space_before = Pt(10)
            p.paragraph_format.space_after = Pt(4)
            set_font(p.add_run('АРХИТЕКТУРНЫЙ ПЛАН'), size=10, color=MUTED, bold=True)
            add_heading(doc, 1, text)
            first_title = False
        else:
            add_heading(doc, level, text)
        i += 1
        continue
    if re.match(r'^[-*]\s+', stripped):
        add_list(doc, re.sub(r'^[-*]\s+', '', stripped), ordered=False)
        i += 1
        continue
    if re.match(r'^\d+\.\s+', stripped):
        add_list(doc, re.sub(r'^\d+\.\s+', '', stripped), ordered=True)
        i += 1
        continue
    add_body(doc, stripped)
    i += 1

doc.core_properties.title = 'Архитектура AI-наставника'
doc.core_properties.subject = 'Архитектурный план проекта'
doc.core_properties.author = 'Codex'
doc.save(OUT)
print(OUT)
