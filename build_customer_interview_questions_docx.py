from docx import Document
from docx.enum.section import WD_SECTION
from docx.enum.table import WD_CELL_VERTICAL_ALIGNMENT
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Inches, Pt, RGBColor


OUT = "/Users/vladimirzharkin/Desktop/Wrapper/Вопросы_заказчику_для_встречи_22-07-2026.docx"

# compact_reference_guide preset
PAGE_WIDTH_DXA = 12240
PAGE_HEIGHT_DXA = 15840
CONTENT_WIDTH_DXA = 9360
TABLE_INDENT_DXA = 120

INK = "203040"
BLUE = "2E74B5"
DARK_BLUE = "1F4D78"
PALE_BLUE = "E8EEF5"
PALE = "F4F6F9"
FIELD_FILL = "F8FAFC"
MUTED = "667085"
BORDER = "CBD5E1"
WHITE = "FFFFFF"
GOLD = "9A6700"


def set_font(run, size=11, color=INK, bold=False, italic=False, name="Calibri"):
    run.font.name = name
    run._element.get_or_add_rPr().rFonts.set(qn("w:ascii"), name)
    run._element.get_or_add_rPr().rFonts.set(qn("w:hAnsi"), name)
    run._element.get_or_add_rPr().rFonts.set(qn("w:eastAsia"), name)
    run.font.size = Pt(size)
    run.font.color.rgb = RGBColor.from_string(color)
    run.bold = bold
    run.italic = italic


def set_cell_shading(cell, fill):
    tc_pr = cell._tc.get_or_add_tcPr()
    shd = tc_pr.find(qn("w:shd"))
    if shd is None:
        shd = OxmlElement("w:shd")
        tc_pr.append(shd)
    shd.set(qn("w:fill"), fill)
    shd.set(qn("w:val"), "clear")


def set_cell_margins(cell, top=80, start=120, bottom=80, end=120):
    tc_pr = cell._tc.get_or_add_tcPr()
    tc_mar = tc_pr.find(qn("w:tcMar"))
    if tc_mar is None:
        tc_mar = OxmlElement("w:tcMar")
        tc_pr.append(tc_mar)
    for edge, value in (("top", top), ("start", start), ("bottom", bottom), ("end", end)):
        node = tc_mar.find(qn(f"w:{edge}"))
        if node is None:
            node = OxmlElement(f"w:{edge}")
            tc_mar.append(node)
        node.set(qn("w:w"), str(value))
        node.set(qn("w:type"), "dxa")


def set_cell_border(cell, **edges):
    tc_pr = cell._tc.get_or_add_tcPr()
    borders = tc_pr.find(qn("w:tcBorders"))
    if borders is None:
        borders = OxmlElement("w:tcBorders")
        tc_pr.append(borders)
    for edge_name, spec in edges.items():
        edge = borders.find(qn(f"w:{edge_name}"))
        if edge is None:
            edge = OxmlElement(f"w:{edge_name}")
            borders.append(edge)
        edge.set(qn("w:val"), spec.get("val", "single"))
        edge.set(qn("w:sz"), str(spec.get("sz", 6)))
        edge.set(qn("w:space"), "0")
        edge.set(qn("w:color"), spec.get("color", BORDER))


def set_row_cant_split(row):
    tr_pr = row._tr.get_or_add_trPr()
    if tr_pr.find(qn("w:cantSplit")) is None:
        tr_pr.append(OxmlElement("w:cantSplit"))


def set_row_min_height(row, height_dxa):
    tr_pr = row._tr.get_or_add_trPr()
    tr_height = OxmlElement("w:trHeight")
    tr_height.set(qn("w:val"), str(height_dxa))
    tr_height.set(qn("w:hRule"), "atLeast")
    tr_pr.append(tr_height)


def set_repeat_header(row):
    tr_pr = row._tr.get_or_add_trPr()
    tbl_header = OxmlElement("w:tblHeader")
    tbl_header.set(qn("w:val"), "true")
    tr_pr.append(tbl_header)


def fixed_table(table, widths, indent=TABLE_INDENT_DXA):
    total = sum(widths)
    table.autofit = False
    tbl = table._tbl
    tbl_pr = tbl.tblPr

    tbl_w = tbl_pr.find(qn("w:tblW"))
    if tbl_w is None:
        tbl_w = OxmlElement("w:tblW")
        tbl_pr.append(tbl_w)
    tbl_w.set(qn("w:w"), str(total))
    tbl_w.set(qn("w:type"), "dxa")

    tbl_ind = tbl_pr.find(qn("w:tblInd"))
    if tbl_ind is None:
        tbl_ind = OxmlElement("w:tblInd")
        tbl_pr.append(tbl_ind)
    tbl_ind.set(qn("w:w"), str(indent))
    tbl_ind.set(qn("w:type"), "dxa")

    layout = tbl_pr.find(qn("w:tblLayout"))
    if layout is None:
        layout = OxmlElement("w:tblLayout")
        tbl_pr.append(layout)
    layout.set(qn("w:type"), "fixed")

    grid = tbl.tblGrid
    for child in list(grid):
        grid.remove(child)
    for width in widths:
        grid_col = OxmlElement("w:gridCol")
        grid_col.set(qn("w:w"), str(width))
        grid.append(grid_col)

    for row in table.rows:
        for idx, cell in enumerate(row.cells):
            width = widths[min(idx, len(widths) - 1)]
            tc_pr = cell._tc.get_or_add_tcPr()
            tc_w = tc_pr.find(qn("w:tcW"))
            if tc_w is None:
                tc_w = OxmlElement("w:tcW")
                tc_pr.append(tc_w)
            tc_w.set(qn("w:w"), str(width))
            tc_w.set(qn("w:type"), "dxa")
            set_cell_margins(cell)
            cell.vertical_alignment = WD_CELL_VERTICAL_ALIGNMENT.CENTER


def add_page_field(paragraph):
    run = paragraph.add_run()
    begin = OxmlElement("w:fldChar")
    begin.set(qn("w:fldCharType"), "begin")
    instr = OxmlElement("w:instrText")
    instr.set(qn("xml:space"), "preserve")
    instr.text = " PAGE "
    separate = OxmlElement("w:fldChar")
    separate.set(qn("w:fldCharType"), "separate")
    text = OxmlElement("w:t")
    text.text = "1"
    end = OxmlElement("w:fldChar")
    end.set(qn("w:fldCharType"), "end")
    run._r.extend([begin, instr, separate, text, end])
    set_font(run, size=8.5, color=MUTED)


def add_page_anchor(doc):
    p = doc.add_paragraph()
    p.paragraph_format.page_break_before = True
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(6)
    p.paragraph_format.line_spacing = Pt(30)
    set_font(p.add_run("\u200b"), size=1, color=WHITE)
    return p


def add_heading(doc, text, level=1, page_break=False):
    if page_break:
        add_page_anchor(doc)
    p = doc.add_paragraph(style=f"Heading {level}")
    run = p.add_run(text)
    return p


def add_text(doc, text, size=11, color=INK, bold=False, italic=False, after=6, align=None):
    p = doc.add_paragraph()
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(after)
    p.paragraph_format.line_spacing = 1.25
    if align is not None:
        p.alignment = align
    set_font(p.add_run(text), size=size, color=color, bold=bold, italic=italic)
    return p


def add_example_box(doc, text, label="Примеры формата ответа. "):
    table = doc.add_table(rows=1, cols=1)
    fixed_table(table, [CONTENT_WIDTH_DXA])
    set_row_cant_split(table.rows[0])
    cell = table.cell(0, 0)
    set_cell_shading(cell, "FFF8E8")
    set_cell_border(
        cell,
        top={"val": "single", "sz": 7, "color": "E6C86E"},
        bottom={"val": "single", "sz": 7, "color": "E6C86E"},
        start={"val": "single", "sz": 18, "color": "E6C86E"},
        end={"val": "single", "sz": 7, "color": "E6C86E"},
    )
    p = cell.paragraphs[0]
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(0)
    p.paragraph_format.line_spacing = 1.08
    set_font(p.add_run(label), size=9.1, color=GOLD, bold=True)
    set_font(p.add_run(text), size=9.1, color=INK)

    spacer = doc.add_paragraph()
    spacer.paragraph_format.space_before = Pt(0)
    spacer.paragraph_format.space_after = Pt(4)
    spacer.paragraph_format.line_spacing = 0.5
    return table


def add_question(doc, number, text, hint=None, priority="Обязательно", answer_lines=2, example=None, page_break=False):
    if page_break:
        add_page_anchor(doc)
    outer = doc.add_table(rows=1, cols=1)
    fixed_table(outer, [CONTENT_WIDTH_DXA])
    set_row_cant_split(outer.rows[0])
    outer_cell = outer.cell(0, 0)
    set_cell_margins(outer_cell, top=0, start=120, bottom=0, end=120)
    nil_border = {"val": "nil", "sz": 0, "color": WHITE}
    set_cell_border(outer_cell, top=nil_border, bottom=nil_border, start=nil_border, end=nil_border)
    placeholder = outer_cell.paragraphs[0]._element
    table = outer_cell.add_table(rows=3, cols=1)
    placeholder.getparent().remove(placeholder)
    fixed_table(table, [CONTENT_WIDTH_DXA - 3 * TABLE_INDENT_DXA])
    set_row_cant_split(table.rows[0])
    set_row_cant_split(table.rows[1])
    set_row_cant_split(table.rows[2])

    q_cell = table.cell(0, 0)
    e_cell = table.cell(1, 0)
    a_cell = table.cell(2, 0)
    set_cell_shading(q_cell, PALE_BLUE if priority == "Обязательно" else PALE)
    set_cell_shading(e_cell, "FFF8E8")
    set_cell_shading(a_cell, FIELD_FILL)
    border_spec = {"val": "single", "sz": 7, "color": BORDER}
    for cell in (q_cell, a_cell):
        set_cell_border(cell, top=border_spec, bottom=border_spec, start=border_spec, end=border_spec)
    set_cell_border(
        e_cell,
        top={"val": "single", "sz": 7, "color": "E6C86E"},
        bottom={"val": "single", "sz": 7, "color": "E6C86E"},
        start={"val": "single", "sz": 18, "color": "E6C86E"},
        end={"val": "single", "sz": 7, "color": "E6C86E"},
    )

    qp = q_cell.paragraphs[0]
    qp.paragraph_format.space_before = Pt(0)
    qp.paragraph_format.space_after = Pt(2 if hint else 0)
    qp.paragraph_format.line_spacing = 1.15
    label = qp.add_run(f"{number}. ")
    set_font(label, size=11, color=DARK_BLUE, bold=True)
    if priority != "Обязательно":
        optional = qp.add_run("ЕСЛИ УСПЕЕМ · ")
        set_font(optional, size=9.2, color=GOLD, bold=True)
    qr = qp.add_run(text)
    set_font(qr, size=11, color=INK, bold=True)

    if hint:
        hp = q_cell.add_paragraph()
        hp.paragraph_format.space_before = Pt(0)
        hp.paragraph_format.space_after = Pt(0)
        hp.paragraph_format.line_spacing = 1.1
        set_font(hp.add_run(hint), size=9.5, color=MUTED, italic=True)

    ep = e_cell.paragraphs[0]
    ep.paragraph_format.space_before = Pt(0)
    ep.paragraph_format.space_after = Pt(0)
    ep.paragraph_format.line_spacing = 1.08
    set_font(ep.add_run("Примеры формата ответа. "), size=9.1, color=GOLD, bold=True)
    set_font(ep.add_run(example or "Укажите конкретное решение, ответственного и проверяемый результат."), size=9.1, color=INK)

    ap = a_cell.paragraphs[0]
    ap.paragraph_format.space_before = Pt(0)
    ap.paragraph_format.space_after = Pt(0)
    for _ in range(max(0, answer_lines - 1)):
        blank = a_cell.add_paragraph()
        blank.paragraph_format.space_before = Pt(0)
        blank.paragraph_format.space_after = Pt(0)
        blank.paragraph_format.line_spacing = 1.0
    set_row_min_height(table.rows[2], 500 + max(0, answer_lines - 1) * 180)

    spacer = doc.add_paragraph()
    spacer.paragraph_format.space_before = Pt(0)
    spacer.paragraph_format.space_after = Pt(5)
    spacer.paragraph_format.line_spacing = 0.7
    return outer


def add_simple_table(doc, headers, rows, widths, font_size=9.3, header_fill=PALE_BLUE, page_break=False):
    if page_break:
        add_page_anchor(doc)
    table = doc.add_table(rows=1, cols=len(headers))
    fixed_table(table, widths)
    set_repeat_header(table.rows[0])
    set_row_cant_split(table.rows[0])
    for idx, (cell, text) in enumerate(zip(table.rows[0].cells, headers)):
        set_cell_shading(cell, header_fill)
        set_cell_border(cell, top={"color": BORDER}, bottom={"color": BORDER}, start={"color": BORDER}, end={"color": BORDER})
        p = cell.paragraphs[0]
        p.paragraph_format.space_after = Pt(0)
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        set_font(p.add_run(text), size=font_size, color=INK, bold=True)
    for values in rows:
        row = table.add_row()
        set_row_cant_split(row)
        for idx, (cell, text) in enumerate(zip(row.cells, values)):
            set_cell_shading(cell, WHITE if len(table.rows) % 2 == 0 else FIELD_FILL)
            set_cell_border(cell, top={"color": BORDER}, bottom={"color": BORDER}, start={"color": BORDER}, end={"color": BORDER})
            p = cell.paragraphs[0]
            p.paragraph_format.space_after = Pt(0)
            p.paragraph_format.line_spacing = 1.08
            if text:
                set_font(p.add_run(text), size=font_size, color=INK)
    return table


doc = Document()
section = doc.sections[0]
section.page_width = Inches(8.5)
section.page_height = Inches(11)
section.top_margin = Inches(1)
section.bottom_margin = Inches(1)
section.left_margin = Inches(1)
section.right_margin = Inches(1)
section.header_distance = Inches(0.492)
section.footer_distance = Inches(0.492)

# Exact compact_reference_guide styles.
styles = doc.styles
normal = styles["Normal"]
normal.font.name = "Calibri"
normal._element.rPr.rFonts.set(qn("w:ascii"), "Calibri")
normal._element.rPr.rFonts.set(qn("w:hAnsi"), "Calibri")
normal._element.rPr.rFonts.set(qn("w:eastAsia"), "Calibri")
normal.font.size = Pt(11)
normal.font.color.rgb = RGBColor.from_string(INK)
normal.paragraph_format.space_before = Pt(0)
normal.paragraph_format.space_after = Pt(6)
normal.paragraph_format.line_spacing = 1.25

for style_name, size, color, before, after in (
    ("Heading 1", 16, BLUE, 18, 10),
    ("Heading 2", 13, BLUE, 14, 7),
    ("Heading 3", 12, DARK_BLUE, 10, 5),
):
    style = styles[style_name]
    style.font.name = "Calibri"
    style._element.rPr.rFonts.set(qn("w:ascii"), "Calibri")
    style._element.rPr.rFonts.set(qn("w:hAnsi"), "Calibri")
    style._element.rPr.rFonts.set(qn("w:eastAsia"), "Calibri")
    style.font.size = Pt(size)
    style.font.bold = True
    style.font.color.rgb = RGBColor.from_string(color)
    style.paragraph_format.space_before = Pt(before)
    style.paragraph_format.space_after = Pt(after)
    style.paragraph_format.keep_with_next = True

# Quiet running furniture.
header = section.header
hp = header.paragraphs[0]
hp.paragraph_format.space_after = Pt(0)
set_font(hp.add_run("AI-НАСТАВНИК | ИНТЕРВЬЮ С ЗАКАЗЧИКО"), size=8.5, color=MUTED, bold=True)
hp.alignment = WD_ALIGN_PARAGRAPH.LEFT

footer = section.footer
fp = footer.paragraphs[0]
fp.paragraph_format.space_after = Pt(0)
fp.alignment = WD_ALIGN_PARAGRAPH.RIGHT
set_font(fp.add_run("Рабочая форма  •  "), size=8.5, color=MUTED)
add_page_field(fp)

# First-page workshop-agenda header pattern.
kicker = doc.add_paragraph()
kicker.paragraph_format.space_before = Pt(6)
kicker.paragraph_format.space_after = Pt(0)
set_font(kicker.add_run("РАБОЧАЯ ФОРМА ВСТРЕЧИ"), size=10, color=BLUE, bold=True)

title = doc.add_paragraph()
title.paragraph_format.space_before = Pt(0)
title.paragraph_format.space_after = Pt(6)
title.paragraph_format.line_spacing = 1.0
set_font(title.add_run("Вопросы представителям заказчика"), size=27, color=DARK_BLUE, bold=True)

subtitle = doc.add_paragraph()
subtitle.paragraph_format.space_before = Pt(0)
subtitle.paragraph_format.space_after = Pt(14)
set_font(subtitle.add_run("Scope, роли, пользовательские сценарии и данные • 22 июля 2026"), size=12.5, color=MUTED)

metric_rows = [[
    "Границы релиза\nчто должно работать",
    "Роли и права\nкто что делает",
    "Сценарии\nкак работает процесс",
    "Данные\nчто и откуда берём",
]]
metrics = add_simple_table(doc, [], [], [2340, 2340, 2340, 2340]) if False else doc.add_table(rows=1, cols=4)
fixed_table(metrics, [2340, 2340, 2340, 2340])
for idx, cell in enumerate(metrics.rows[0].cells):
    set_cell_shading(cell, "FFF8E8")
    set_cell_border(cell, top={"color": "E6C86E", "sz": 8}, bottom={"color": "E6C86E", "sz": 8}, start={"color": "E6C86E", "sz": 8}, end={"color": "E6C86E", "sz": 8})
    p = cell.paragraphs[0]
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    p.paragraph_format.space_after = Pt(0)
    label, detail = metric_rows[0][idx].split("\n")
    set_font(p.add_run(label + "\n"), size=10, color=GOLD, bold=True)
    set_font(p.add_run(detail), size=8.8, color=INK)

add_text(doc, "Уже зафиксировано", size=12, color=DARK_BLUE, bold=True, after=4)
fixed_box = doc.add_table(rows=1, cols=1)
fixed_table(fixed_box, [CONTENT_WIDTH_DXA])
fixed_cell = fixed_box.cell(0, 0)
set_cell_shading(fixed_cell, PALE)
set_cell_border(fixed_cell, top={"color": BORDER}, bottom={"color": BORDER}, start={"color": BLUE, "sz": 18}, end={"color": BORDER})
fixed_p = fixed_cell.paragraphs[0]
fixed_p.paragraph_format.space_after = Pt(0)
fixed_p.paragraph_format.line_spacing = 1.2
fixed_text = (
    "В первом продукте обязательны оба контура: AI-наставник и система развития/контроля. "
    "Финальную оценку физической работы даёт человек. Пилот относится к одному филиалу. "
    "Сроки этапов развития являются ориентирами, а не жёсткими нормативами. "
    "Сотруднику нужен мобильный доступ, HR и руководителям — веб-интерфейс; конкретные каналы уточняются через сценарии. "
    "База знаний включает уроки, инструкции, регламенты, чек-листы, FAQ, лучшие практики и внутренние документы."
)
set_font(fixed_p.add_run(fixed_text), size=10.3, color=INK)

add_text(doc, "Данные встречи", size=12, color=DARK_BLUE, bold=True, after=4)
meeting = add_simple_table(
    doc,
    ["Поле", "Заполнить"],
    [
        ("Участники со стороны заказчика", ""),
        ("Участники со стороны команды", ""),
        ("Фактическая дата и время", ""),
        ("Кто ведёт протокол", ""),
    ],
    [2600, 6760],
    font_size=9.5,
)

add_text(doc, "Как пользоваться", size=12, color=DARK_BLUE, bold=True, after=4)
add_text(
    doc,
    "Все вопросы без специальной пометки — основные. Если времени не хватит, вопросы с пометкой «Если успеем» перенесите в список уточнений. Светло-жёлтые блоки показывают только формат возможного ответа и не являются согласованными решениями. Пустые поля ниже расширяются автоматически.",
    size=10.3,
    color=MUTED,
    after=0,
)


QUESTION_EXAMPLES = {
    1: "Вариант: «15 сентября — демонстрация сквозного сценария; 1 октября — запуск пилота». Другой вариант: «30 сентября — версия передана в регулярное использование филиалу».",
    2: "«5 сотрудников, 2 мастера, 1 HR и 1 руководитель». Или: «3 кандидата практикума и 4 действующих сотрудника; все работают в одном филиале».",
    3: "«Scope и приёмку подтверждает собственник; HR-процесс — руководитель HR; контент — старший мастер; доступы — IT-специалист. Указать ФИО и канал связи».",
    4: "«Сотрудник получает ответ AI со ссылкой на источник; отправляет фотоотчёт; мастер возвращает его на доработку; HR видит причину задержки и следующий шаг».",
    5: "«Неприемлемо: AI выдумывает стандарт или теряются оценки. Допустимо: материалы загружаются вручную, отчёт формируется до 10 секунд, часть уведомлений отправляет HR».",
    6: "«Демонстрация каждый вторник; ответ заказчика — за 2 рабочих дня; новые функции после 25 августа идут в следующий релиз».",
    7: "«Платная теория → тест → практикум 5 дней → решение о найме → адаптация → контрольная точка. На каждом шаге фиксируются статус, результат, комментарий и ответственный».",
    8: "«Теория начинается после оплаты; завершается при тесте не ниже 80%; этап приостанавливает HR; повторно открывает HR после согласования с куратором».",
    9: "«К2.1 — такой-то набор работ; в него входят такие-то элементы и навыки; подтверждение — чек-лист мастера и принятые работы». Нужна такая расшифровка для каждого кода.",
    10: "«Коэффициент 1,05 присваивается после освоения навыков A и B и трёх принятых работ; мастер подтверждает практику, HR оформляет переход».",
    11: "«Стандартную карту назначает HR; мастер меняет порядок практики; параллельно можно осваивать не более двух совместимых навыков; AI только рекомендует следующий шаг».",
    12: "«После провала — статус “повторить”, разбор ошибок и новая попытка; после трёх неудач — уведомление HR и решение человека. Переделка связана с исходным заданием».",
    13: "«Две неудачные попытки при доступной практике — затруднение сотрудника. Нет подходящей работы более трёх дней — организационная задержка, ответственен планировщик».",
    14: "«Найм подтверждает HR после экзамена и заключения мастера; переход на коэффициент подтверждает руководитель после обязательных навыков и установленного числа принятых работ».",
    15: "«В пилоте участвуют сотрудник, мастер, HR, планировщик и руководитель; функции куратора выполняет HR». Или: «Кандидат и стажёр — разные статусы одной роли».",
    16: "«HR совмещает роль куратора; отсутствующего мастера заменяет старший мастер; замещение фиксирует руководитель филиала и оно действует до указанной даты».",
    17: "«HR создаёт пользователей и назначает карты; руководитель меняет роли; владелец контента обновляет материалы; настройки уведомлений меняет ответственный за систему».",
    18: "«Сотрудник видит только свою переписку; мастер — краткую сводку по ошибкам; HR — полную историю при наличии основания; руководитель — только агрегированные риски».",
    19: "«Мастер может исправить свою оценку в течение суток; HR — этап и время с обязательной причиной; система хранит автора, дату, старое и новое значение без удаления».",
    20: "«План ведётся в Google Таблице, обновляется планировщиком дважды в день; дадим обезличенный файл за последние 14 дней; API нет, доступна выгрузка XLSX».",
    21: "«Планировщик учитывает недостающий навык, допуск, сложность автомобиля, срок заказа и доступность мастера; мастер подтверждает назначение».",
    22: "«В первом релизе планировщик вручную выбирает навык из справочника». Или: «План импортируется из CSV раз в день, а спорные связи уточняются вручную».",
    23: "«HR создаёт запрос “нужна практика по навыку X”; планировщик принимает его, назначает машину и дату либо отклоняет с причиной; HR видит статус».",
    24: "«Для простого задания — чек-лист и две фотографии; для сложного шва — короткое видео; для завершения этапа — экзамен и подтверждение мастера».",
    25: "«Чек-лист: подготовка поверхности, чистота, натяжение, края и дефекты; оценка 0–2; статусы “принято”, “переделка”, “нужна помощь”; комментарий обязателен при ошибке».",
    26: "«Переделка создаётся как новая попытка исходного задания; оценки обоих мастеров сохраняются; спор решает старший мастер, сотрудник видит итог и пояснение».",
    27: "«Отчёт проверяется за 4 рабочих часа; через 2 часа напоминание мастеру, через 4 — куратору; при отсутствии мастера работу принимает назначенный заместитель».",
    28: "«Уроки находятся в GetCourse; дадим тестовый просмотр и скачивание разрешённых видео; прогресс выгружается раз в неделю в CSV; API недоступен».",
    29: "«Сотрудники и этапы — таблица HR; навыки — утверждённая матрица; оценки — записи мастеров; производственный план — таблица планировщика. Для каждого источника указан владелец».",
    30: "«В пилот переносим 10 сотрудников и историю за 6 месяцев: 40 уроков, 60 видео и около 300 отчётов; полный архив переносим после пилота».",
    31: "«Приоритет: утверждённый регламент → рабочая инструкция → урок → мнение мастера. При конфликте AI не выбирает сам, а передаёт вопрос владельцу контента».",
    32: "«Фото JPG/HEIC до 10 МБ; видео MP4 до 2 минут; хранение 1 год; доступ сотруднику, назначенному мастеру и HR; материалы клиентов — только после обезличивания».",
    33: "«Передадим таблицу с 30 вопросами и 15 ошибками: формулировка, правильный источник, роль сотрудника и частота». Или: «Выгрузим обезличенный чат за последний месяц».",
    34: "«Ответ — 2–4 предложения, затем шаги; при риске — предупреждение; в конце ссылка на регламент или таймкод видео. Без длинного вступления».",
    35: "«AI говорит, что подтверждённого ответа нет, не предполагает, создаёт обращение мастеру и прикладывает вопрос, сотрудника, этап и найденные противоречия».",
    36: "«AI использует текущий этап, результаты тестов и подтверждённые ошибки. Сотрудник видит факты и рекомендации, но не личные заметки HR и непроверенные AI-гипотезы».",
    37: "«После каждого урока — 3 вопроса; успех от 80%; две попытки; затем AI объясняет ошибки, а при повторном провале подключает наставника».",
    38: "«AI сам назначает безопасные тесты и повторение материала; практику на учебном образце предлагает; работу на автомобиле клиента назначает только мастер».",
    39: "«Повторить урок AI может рекомендовать автоматически; новое практическое задание подтверждает мастер; переход этапа или коэффициента — HR либо руководитель».",
    40: "«Риск безопасности — сразу мастеру, ответ до 15 минут; вопрос по клиентскому заказу — планировщику, ответ до 2 часов; эмоциональный конфликт — HR в тот же день».",
    41: "«Тон дружелюбный и деловой, основной язык русский; короткие сообщения; обратная связь — “полезно/неполезно” и комментарий, который получает владелец контента».",
    42: "«Telegram: вопросы AI, уведомления и быстрый план дня. Мобильный веб: уроки, тесты, чек-листы, загрузка файлов и подробный прогресс».",
    43: "«На первом экране: сотрудники с риском и ожидающие проверки. “Застрял” — нет прогресса 3 дня; “риск” — две неудачные проверки; “нужен наставник” — повтор одной ошибки».",
    44: "«Руководитель видит прогресс команды, этапы и риски; не видит полную переписку с AI, личные комментарии HR и чувствительные данные без необходимости».",
    45: "«Учёт нужен для контроля ритма адаптации, не для расчёта зарплаты; забытый выход исправляет HR с причиной; выезд отмечается отдельным статусом».",
    46: "«Отчёт не проверен 4 часа — Telegram мастеру; практики нет 3 дня — HR и планировщику; повтор ошибки — сотруднику и куратору; тихие часы 21:00–08:00».",
    47: "«Фильтры: филиал, этап, мастер и зона риска; ежедневный список рисков; еженедельный XLSX по прогрессу; карточка сотрудника выгружается по запросу».",
    48: "«Сотрудники входят через Telegram; HR и руководители — по корпоративной почте; поддерживаем Android 10+; загрузка должна продолжаться после краткого обрыва связи».",
    49: "«Разрешены тексты утверждённых уроков и обезличенный этап сотрудника; запрещены данные клиентов и коммерческие документы; переписка хранится 90 дней, удаление — по запросу HR».",
    50: "«Согласован Scope v1.3 от 22.07.2026; подтверждают директор заказчика и руководитель проекта; ссылка на документ — …».",
    51: "«Расшифровку К2.1 даёт руководитель обучения до 24 июля; правила хранения видео уточняет IT до 25 июля; до ответа решения помечены как открытые».",
    52: "«Дорожная карта — HR до 23 июля; тестовый доступ к платформе — IT до 24 июля; производственный план — планировщик до 25 июля».",
    53: "«Следующая проверка — 29 июля в 14:00; команда показывает путь сотрудника от урока и вопроса AI до фотоотчёта, оценки мастера и обновления карточки HR».",
}


question_no = 1


def q(text, hint=None, priority="Обязательно", lines=2, page_break=False):
    global question_no
    add_question(doc, question_no, text, hint, priority, lines, QUESTION_EXAMPLES[question_no], page_break)
    question_no += 1


add_heading(doc, "1. Первый релиз, пилот и приёмка", 1, page_break=True)
q(
    "Какую точную дату считаем первым обязательным результатом и что должно произойти в этот день: демонстрация, начало пилота или передача версии в регулярное использование?",
    "Нужно устранить расхождение между датой 15 сентября в рабочем плане и формулировкой «к октябрю».",
)
q(
    "Кто именно войдёт в первый пилот и сколько будет пользователей каждого типа?",
    "Уточнить отдельно: кандидаты на обучении, участники практикума, принятые сотрудники, мастера, HR и руководители. Один филиал уже зафиксирован.",
)
q(
    "Кто со стороны заказчика принимает окончательное решение по scope и приёмке, а кто отвечает за HR-процесс, учебный контент, производственный план и технические доступы?",
    "Нужны конкретные люди и удобный канал связи по каждому направлению.",
)
q(
    "Какими наблюдаемыми проверками заказчик подтвердит, что первый релиз принят?",
    "Просить формулировать через действие и результат: кто что делает в системе и что должен увидеть. Охватить и AI-наставника, и систему развития.",
    lines=3,
)

add_page_anchor(doc)
readiness_title = add_text(doc, "Какой уровень готовности нужен по каждому обязательному блоку к первой дате?", size=11, color=INK, bold=True, after=4)
readiness_title.paragraph_format.keep_with_next = True
readiness_intro = add_text(doc, "Стабильно — для регулярной работы; бета — сквозной сценарий работает, но известны ограничения; прототип — демонстрация с допустимыми ручными шагами.", size=9.3, color=MUTED, italic=True, after=4)
readiness_intro.paragraph_format.keep_with_next = True
add_example_box(
    doc,
    "«Дорожная карта — стабильно; AI-ответы — бета; фото/видео — прототип». Или: «Все сквозные сценарии — бета, а алерты и учёт времени — прототип с ручными действиями».",
)
readiness_rows = [
    ("Дорожная карта, этапы, навыки и следующий шаг", ""),
    ("AI-наставник и ответы по базе знаний", ""),
    ("Задания, фото/видео и оценка человеком", ""),
    ("Карточка сотрудника и HR Dashboard", ""),
    ("Учёт прихода и ухода", ""),
    ("Telegram и мобильный веб-интерфейс", ""),
    ("Алерты, напоминания и краткие сводки", ""),
]
add_simple_table(doc, ["Блок", "Стабильно / бета / прототип"], readiness_rows, [6100, 3260], font_size=9.3)

q(
    "Какие ошибки или ограничения сделают первый релиз неприемлемым, а какие временные ручные действия и шероховатости допустимы?",
    "Не обсуждать отказ от одного из двух контуров; обсуждать глубину и качество реализации каждого.",
    lines=4,
)
q(
    "Как быстро представители заказчика будут проверять промежуточные версии и в какой момент новые пожелания перестают входить в первый релиз?",
    "Зафиксировать периодичность демонстраций, срок ответа и дату заморозки новых функций.",
    priority="Если успеем",
    lines=4,
)


add_heading(doc, "2. Путь сотрудника и правила развития", 1, page_break=True)
q(
    "Можете провести нас по пути одного реального сотрудника — от платной теории и практикума до его текущего уровня — и показать, какие записи и решения появляются на каждом шаге?",
    "Лучше разбирать конкретный обезличенный пример, а не идеальную схему.",
    lines=3,
)
q(
    "Как официально называются этапы и статусы сотрудника, и по каким событиям система должна понимать, что этап начался, завершён, приостановлен или открыт повторно?",
    "Сроки этапов уже считаем ориентирами; здесь нужны фактические события и статусы.",
)
q(
    "Что точно означают комплекты К2.1, К3.1 и следующие обозначения, какие работы и навыки входят в каждый комплект?",
    "Попросить действующий документ или таблицу с расшифровкой.",
    lines=3,
)
q(
    "Как связаны этапы, конкретные навыки и коэффициенты 0 / 1,05 / 1,1 / 1,15 / 1,2?",
    "Для каждого перехода нужны обязательные навыки, доказательства и лицо, которое подтверждает готовность.",
    lines=3,
)
q(
    "Кто назначает сотруднику дорожную карту и следующий шаг, когда маршрут можно изменить и можно ли осваивать несколько навыков параллельно?",
    "Уточнить, какие решения предлагает AI, а какие обязательно подтверждает человек.",
)
q(
    "Что должно происходить в системе при провале проверки, переделке, временной остановке обучения или возврате на предыдущий этап?",
    "Нужны статусы, следующий шаг, уведомления и тот, кто принимает решение.",
    lines=4,
)
q(
    "Как отличить ситуацию, когда сотрудник застрял из-за своих ошибок, от ситуации, когда ему просто не дали подходящую машину или практику?",
    "Зафиксировать причины задержки, ответственного и правильную рекомендацию системы.",
    lines=4,
)
q(
    "Кто и на основании каких доказательств принимает решение о найме после практикума и о переходе на следующий этап или коэффициент?",
    "Также уточнить различия терминов «кандидат», «студент», «стажёр» и «сотрудник».",
    lines=4,
    page_break=True,
)


add_heading(doc, "3. Роли, права и ответственность", 1, page_break=False)
q(
    "Какие роли реально участвуют в первом пилоте и как заказчик называет их в повседневной работе?",
    "Проверить: кандидат/студент, стажёр, сотрудник, куратор, мастер, HR, планировщик, руководитель. Не вводить отдельного администратора без подтверждения.",
)

add_text(doc, "Для каждой подтверждённой роли: что она видит, изменяет и подтверждает?", size=11, color=INK, bold=True, after=4)

# Clarify the permissions matrix with concrete, explicitly non-binding examples.
example_box = doc.add_table(rows=1, cols=1)
fixed_table(example_box, [CONTENT_WIDTH_DXA])
example_cell = example_box.cell(0, 0)
set_cell_shading(example_cell, "FFF8E8")
set_cell_border(
    example_cell,
    top={"color": "E6C86E", "sz": 7},
    bottom={"color": "E6C86E", "sz": 7},
    start={"color": "E6C86E", "sz": 18},
    end={"color": "E6C86E", "sz": 7},
)
example_p = example_cell.paragraphs[0]
example_p.paragraph_format.space_before = Pt(0)
example_p.paragraph_format.space_after = Pt(3)
example_p.paragraph_format.line_spacing = 1.08
set_font(example_p.add_run("Как отвечать. "), size=9.2, color=GOLD, bold=True)
set_font(example_p.add_run("«Видит» — какие данные может только просматривать; «изменяет» — что может создавать или редактировать; «подтверждает» — какое решение становится официальным и меняет статус процесса."), size=9.2, color=INK)

examples = (
    ("Сотрудник", "видит свой этап и задания", "загружает фото/видео и комментарий", "подтверждает отправку отчёта, но не качество работы"),
    ("Мастер", "видит задание, отчёт и чек-лист", "ставит оценку и пишет замечание", "подтверждает: «пройдено» или «на доработку»"),
    ("HR", "видит карточку, прогресс и риски", "корректирует маршрут или данные сотрудника", "подтверждает найм или переход, если это его полномочие"),
    ("Планировщик", "видит запрос на практику и производственный план", "назначает машину, дату или работу", "подтверждает, что возможность практики предоставлена"),
)
for role, sees, changes, confirms in examples:
    p = example_cell.add_paragraph()
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(1)
    p.paragraph_format.line_spacing = 1.05
    set_font(p.add_run(f"Пример — {role}: "), size=8.8, color=DARK_BLUE, bold=True)
    set_font(p.add_run(f"видит — {sees}; изменяет — {changes}; подтверждает — {confirms}."), size=8.8, color=INK)

note_p = example_cell.add_paragraph()
note_p.paragraph_format.space_before = Pt(2)
note_p.paragraph_format.space_after = Pt(0)
note_p.paragraph_format.line_spacing = 1.05
set_font(note_p.add_run("Это только примеры формата ответа, а не предложенная матрица прав."), size=8.8, color=GOLD, bold=True, italic=True)

example_spacer = doc.add_paragraph()
example_spacer.paragraph_format.space_before = Pt(0)
example_spacer.paragraph_format.space_after = Pt(4)
example_spacer.paragraph_format.line_spacing = 0.5

role_rows = [
    ("Кандидат / студент", "", "", ""),
    ("Стажёр / сотрудник", "", "", ""),
    ("Куратор", "", "", ""),
    ("Мастер", "", "", ""),
    ("HR", "", "", ""),
    ("Планировщик", "", "", ""),
    ("Руководитель", "", "", ""),
]
add_simple_table(doc, ["Роль", "Видит", "Изменяет", "Подтверждает"], role_rows, [2200, 2500, 2360, 2300], font_size=8.8, page_break=True)

q(
    "Может ли один человек совмещать несколько ролей и кто временно заменяет отсутствующего мастера, куратора, HR или планировщика?",
    "Нужны правила замещения, а не только названия ролей.",
)
q(
    "Кто на практике будет создавать пользователей, менять роли, редактировать дорожные карты, навыки, материалы и настройки?",
    "Это вопрос о действиях и ответственности; отдельную роль «администратор» заранее не предполагаем.",
)
q(
    "Кто может видеть полную переписку сотрудника с AI, краткие AI-сводки, слабые стороны, зоны риска и личные комментарии?",
    "Отдельно уточнить права сотрудника, мастера, HR и руководителя.",
    lines=6,
)
q(
    "Кто может исправлять уже подтверждённые оценки, этапы и отметки времени, и какую историю изменений нужно сохранять?",
    "Уточнить обязательность причины исправления и возможность отмены ошибочного действия.",
    lines=6,
)


add_heading(doc, "4. Практика и производственный план", 1)
q(
    "Где сейчас ведётся производственный план, кто его формирует, когда он обновляется и можно ли получить обезличенный пример за 1–2 недели?",
    "Зафиксировать формат: Google Таблица, CRM, чат, файл или другая система; наличие выгрузки/API.",
)
q(
    "Как сегодня решают, на какую машину, элемент, локацию и к какому мастеру поставить конкретного сотрудника?",
    "Нужны факторы решения: уровень, недостающий навык, допуск, сложность, сроки заказа и доступность мастера.",
)
q(
    "Как в первой версии связать производственную работу с нужным навыком и практическим заданием: вручную, из справочника или через импорт плана?",
    "Оба контура обязательны; здесь выбирается допустимая глубина интеграции на первом этапе.",
    page_break=True,
)
q(
    "Как HR сейчас сообщает планировщику, кому и какая практика нужна, и каким должен быть результат этого запроса в системе?",
    "Уточнить статусы: предложено, принято в план, назначено, выполнено, не состоялось — и причины.",
)
q(
    "Что является доказательством выполнения каждого типа практики: отметка мастера, чек-лист, фото, видео, экзамен или факт выполненного заказа?",
    "Для разных заданий допустимы разные доказательства; попросить 3–5 реальных примеров.",
)
q(
    "Как мастер проверяет работу: какие пункты чек-листа, шкала, типовые ошибки и статусы должны быть доступны?",
    "Минимум: принято, нужна переделка, нужна помощь; уточнить комментарий, оценку навыка и обязательные поля.",
    lines=4,
)
q(
    "Как оформляются переделка, повторная попытка и спорная или противоречивая оценка двух мастеров?",
    "Нужно понять, кто принимает итоговое решение и что видит сотрудник.",
    lines=4,
    page_break=True,
)
q(
    "За какое время мастер должен проверить отчёт и кому напоминать, если проверка задерживается?",
    "Также уточнить, кто может принять работу вместо назначенного мастера.",
    priority="Если успеем",
    lines=4,
)


add_heading(doc, "5. Данные, материалы и доступы", 1, page_break=True)
add_text(doc, "Какие материалы заказчик передаст, в каком формате и к какой дате?", size=11, color=INK, bold=True, after=4)
add_example_box(
    doc,
    "«Дорожная карта — XLSX, отвечает HR, срок 23 июля; производственный план — обезличенный XLSX, отвечает планировщик, срок 25 июля; видео — доступ на просмотр, отвечает владелец обучения».",
)
data_rows = [
    ("Приложение 1 / дорожная карта", "", "", ""),
    ("Все рабочие таблицы HR", "", "", ""),
    ("Истории 3–5 сотрудников", "", "", ""),
    ("Матрица навыков и коэффициентов", "", "", ""),
    ("Примеры оценок мастеров", "", "", ""),
    ("Производственный план за 1–2 недели", "", "", ""),
    ("Экзамены, тесты и чек-листы", "", "", ""),
    ("Уроки, видео, инструкции, регламенты, FAQ", "", "", ""),
    ("Примеры уведомлений и отчётов", "", "", ""),
]
add_simple_table(doc, ["Материал", "Формат", "Ответственный", "Срок"], data_rows, [4100, 1550, 1900, 1810], font_size=8.6)

q(
    "На какой платформе лежат уроки и какие доступы реально можно дать: просмотр, скачивание видео, экспорт пользователей и прогресса, API или только ручная выгрузка?",
    "Попросить технический контакт и тестовый доступ.",
    page_break=True,
)
q(
    "Что является источником истины по сотрудникам, этапам, навыкам, оценкам, графику и производственному плану, если данные расходятся в нескольких таблицах?",
    "Для каждого вида данных нужен владелец и правило разрешения расхождений.",
)
q(
    "Какой объём истории нужно перенести в первую версию и сколько реально будет сотрудников, материалов, уроков, видео и практических отчётов?",
    "Разделить: данные для пилота и полный архив компании.",
    priority="Если успеем",
)
q(
    "Какие источники знаний считаются официальными, кто утверждает изменения и что делать, если урок, инструкция и мнение мастера противоречат друг другу?",
    "Нужны приоритет источников, версии, дата обновления и ответственный за содержание.",
    lines=6,
)
q(
    "Какие ограничения есть у фото и видео: допустимый размер, длительность, формат, срок хранения и круг лиц с доступом?",
    "Отдельно уточнить, можно ли хранить материалы с автомобилями клиентов и рабочими площадками.",
    priority="Если успеем",
    lines=6,
    page_break=True,
)


add_heading(doc, "6. Поведение AI-наставника", 1)
q(
    "Можете передать 20–30 реальных вопросов сотрудников и 10–15 типичных ошибок или ситуаций, с которыми они сталкиваются?",
    "Нужны реальные формулировки из чатов, практикума и работы, обезличенные при необходимости.",
)
q(
    "Как должен выглядеть хороший ответ AI: краткость, пошаговый формат, предупреждение по технике безопасности, ссылка на документ или таймкод видео?",
    "Попросить оценить 2–3 примера желаемого ответа.",
)
q(
    "Что AI должен делать, если надёжного ответа нет, источники противоречат друг другу или вопрос касается конкретного клиентского заказа?",
    "Зафиксировать: что сказать сотруднику, кому передать вопрос и какие данные приложить.",
    page_break=True,
)
q(
    "Какие данные о конкретном сотруднике AI может использовать для персонализации, и что из своих сильных сторон, ошибок и рекомендаций видит сам сотрудник?",
    "Разделить факты, человеческие оценки, AI-предположения и скрытые служебные заметки.",
)
q(
    "Когда AI должен проверять понимание, сколько вопросов задавать, сколько попыток разрешать и что считать успешным результатом?",
    "Уточнить связь результата с уроком, навыком и следующим шагом.",
)
q(
    "Какие практические задания AI может назначать сам, какие только предлагать, а какие может назначить исключительно человек?",
    "Финальную оценку физической работы всегда оставляем человеку.",
    lines=3,
)
q(
    "По каким правилам AI предлагает следующий шаг и в каких случаях рекомендация должна быть подтверждена HR, мастером или руководителем?",
    "Нужно отделить совет от решения, которое меняет этап, уровень или план работ.",
    lines=3,
    page_break=True,
)
q(
    "В каких ситуациях AI обязан немедленно передать вопрос человеку, кому именно и за какое время сотрудник должен получить ответ?",
    "Примеры: безопасность, риск повреждения автомобиля, конфликт стандартов, повторяющаяся ошибка, эмоционально сложная ситуация.",
    lines=3,
)
q(
    "Каким должен быть тон AI, на каких языках он должен работать и как сотрудник сообщает, что ответ был неверным или неполезным?",
    "Уточнить допустимую мотивацию, юмор, длину сообщений и способ исправления базы знаний.",
    priority="Если успеем",
    lines=3,
)


add_heading(doc, "7. Интерфейсы, Dashboard, время и безопасность", 1, page_break=True)
q(
    "Какие действия сотрудник должен выполнять прямо в Telegram, а какие удобнее вынести в мобильный веб-интерфейс?",
    "Разобрать отдельно: вопрос AI, план дня, урок, тест, чек-лист, фото/видео, приход/уход, прогресс и уведомления.",
)
q(
    "Что HR должен увидеть на первом экране каждое утро и по каким точным правилам сотрудник попадает в зоны «отстаёт», «застрял», «риск» или «нужен наставник»?",
    "Порог каждого риска должен опираться на проверяемые факты.",
)
q(
    "Чем должен отличаться доступ руководителя от доступа HR и какие детали сотрудника руководителю показывать нельзя или не нужно?",
    "Отдельно уточнить персональные данные, переписку, оценки и комментарии.",
)
q(
    "Для какой бизнес-задачи нужен учёт прихода и ухода именно в этой системе и какие правила действуют для опозданий, выездов, забытых отметок и исправлений?",
    "Проверить, есть ли действующая система учёта; серверное время и история исправлений уже заложены в архитектуру.",
)
q(
    "Какие события требуют уведомления, кто их получает, через какой канал, через какое время и в какие часы уведомления запрещены?",
    "Примеры: просрочен этап, нет нужной практики, отчёт ждёт проверки, повторяется ошибка, не закрыта смена.",
)
q(
    "Какие фильтры, отчёты и выгрузки реально нужны HR и руководителю в первом релизе?",
    "Уточнить периодичность: ежедневно, еженедельно, по завершению этапа или по запросу.",
    priority="Если успеем",
    lines=4,
)
q(
    "Как пользователи будут входить в систему и какие ограничения есть у рабочих устройств и связи?",
    "Личные или корпоративные телефоны, Telegram-аккаунты, корпоративная почта, слабый интернет на выездах, общий компьютер.",
    priority="Если успеем",
    lines=4,
)
q(
    "Какие персональные и внутренние данные разрешено передавать внешней AI-модели, кто даёт согласие и каковы правила хранения, удаления и выгрузки данных?",
    "Отдельно уточнить переписку, оценки, фото/видео, данные клиентов и коммерческие документы.",
    lines=4,
    page_break=True,
)


add_heading(doc, "8. Пользовательские сценарии для подтверждения", 1, page_break=False)
add_text(
    doc,
    "Для каждого сценария спросите: нужен ли он в первом релизе и насколько готовым должен быть? Отметки: «стабильно», «бета», «прототип» или «позже». Это не выбор между AI и системой развития — оба контура уже обязательны.",
    size=10.3,
    color=INK,
    after=8,
)
add_example_box(
    doc,
    "«Сценарий 7 — бета: AI отвечает по утверждённым материалам, но ссылки на видео пока добавляются вручную». Или: «Сценарий 15 — прототип: переход выполняет HR после рекомендации системы».",
)
use_cases = [
    "HR создаёт или импортирует сотрудника и назначает ему дорожную карту.",
    "Сотрудник видит текущий этап, освоенные и недостающие навыки, а также следующий шаг.",
    "Сотрудник начинает день и видит план обучения и практики.",
    "Сотрудник отмечает приход и уход; HR исправляет ошибку с указанием причины.",
    "Сотрудник сообщает «день не по плану», указывает причину и получает скорректированный следующий шаг.",
    "Сотрудник открывает урок, проходит проверку понимания и видит результат попытки.",
    "Сотрудник задаёт вопрос AI и получает ответ по утверждённым материалам со ссылкой или таймкодом.",
    "AI задаёт уточняющие вопросы и проверяет, понял ли сотрудник объяснение.",
    "AI предлагает или назначает практическое задание в пределах согласованных правил.",
    "Сотрудник отправляет фото/видеоотчёт и комментарий по практическому заданию.",
    "Мастер принимает работу, указывает ошибки либо отправляет её на переделку.",
    "Подтверждённая человеком оценка обновляет карту навыков и готовность к следующему этапу.",
    "HR видит, кто застрял, почему это произошло и на каких фактах основан вывод.",
    "Система определяет недостающую практику и помогает сформировать запрос планировщику.",
    "Уполномоченный человек переводит сотрудника на следующий этап или коэффициент.",
    "Система напоминает о контрольном сроке, отсутствии практики, непроверенном отчёте или незакрытой смене.",
    "HR получает краткую сводку и рекомендацию AI, а при необходимости открывает полную подтверждающую историю.",
    "Руководитель видит общую картину по развитию сотрудников без лишних персональных деталей.",
    "Если AI не уверен или ситуация требует человека, вопрос передаётся нужной роли вместе с контекстом.",
    "Ответственный сотрудник обновляет дорожные карты, роли и материалы с сохранением истории изменений.",
]
uc_rows = [(f"{idx}. {text}", "") for idx, text in enumerate(use_cases, 1)]
add_simple_table(doc, ["Сценарий", "Готовность к первому релизу / комментарий"], uc_rows, [6360, 3000], font_size=9.0)


add_heading(doc, "9. Итог встречи", 1, page_break=False)
q("Какая версия scope считается согласованной по итогам встречи?", "Указать название/дату документа и кто его подтверждает.", lines=5)
q("Какие вопросы остались без решения, кто должен на них ответить и к какой дате?", lines=6)
q("Какие материалы и доступы заказчик обещал передать, кто отвечает и когда?", lines=6, page_break=True)
q("Когда состоится следующая проверка результата и что команда должна к ней показать?", lines=5)

doc.core_properties.title = "Вопросы представителям заказчика — AI-наставник"
doc.core_properties.subject = "Рабочая форма интервью: scope, роли, сценарии и данные"
doc.core_properties.author = "Владимир Жаркин"
doc.core_properties.keywords = "AI-наставник, интервью, заказчик, scope, роли, сценарии, данные"
doc.save(OUT)
print(OUT)
