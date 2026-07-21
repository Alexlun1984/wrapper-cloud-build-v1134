from docx import Document
from docx.enum.section import WD_SECTION_START
from docx.enum.table import WD_CELL_VERTICAL_ALIGNMENT, WD_TABLE_ALIGNMENT
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Inches, Pt, RGBColor


OUT = "Рабочая_тетрадь_по_MVP_AI-наставника.docx"

INK = "1F2933"
BLUE = "2E74B5"
DARK_BLUE = "1F4D78"
MUTED = "667085"
LIGHT = "F2F4F7"
PALE_BLUE = "E8EEF5"
PALE_GOLD = "FFF8E8"
WHITE = "FFFFFF"


def set_font(run, size=11, color=INK, bold=None, italic=None, name="Calibri"):
    run.font.name = name
    run._element.rPr.rFonts.set(qn("w:ascii"), name)
    run._element.rPr.rFonts.set(qn("w:hAnsi"), name)
    run.font.size = Pt(size)
    run.font.color.rgb = RGBColor.from_string(color)
    if bold is not None:
        run.bold = bold
    if italic is not None:
        run.italic = italic


def shade(cell, color):
    tc_pr = cell._tc.get_or_add_tcPr()
    shd = tc_pr.find(qn("w:shd"))
    if shd is None:
        shd = OxmlElement("w:shd")
        tc_pr.append(shd)
    shd.set(qn("w:fill"), color)


def set_cell_width(cell, dxa):
    tc_pr = cell._tc.get_or_add_tcPr()
    tc_w = tc_pr.find(qn("w:tcW"))
    if tc_w is None:
        tc_w = OxmlElement("w:tcW")
        tc_pr.append(tc_w)
    tc_w.set(qn("w:w"), str(dxa))
    tc_w.set(qn("w:type"), "dxa")


def set_cell_margins(cell, top=90, start=120, bottom=90, end=120):
    tc_pr = cell._tc.get_or_add_tcPr()
    margins = tc_pr.first_child_found_in("w:tcMar")
    if margins is None:
        margins = OxmlElement("w:tcMar")
        tc_pr.append(margins)
    for side, value in [("top", top), ("start", start), ("bottom", bottom), ("end", end)]:
        node = margins.find(qn(f"w:{side}"))
        if node is None:
            node = OxmlElement(f"w:{side}")
            margins.append(node)
        node.set(qn("w:w"), str(value))
        node.set(qn("w:type"), "dxa")


def set_cell_border(cell, color="D7DBE2", size="6"):
    tc_pr = cell._tc.get_or_add_tcPr()
    borders = tc_pr.first_child_found_in("w:tcBorders")
    if borders is None:
        borders = OxmlElement("w:tcBorders")
        tc_pr.append(borders)
    for edge in ("top", "left", "bottom", "right"):
        tag = qn(f"w:{edge}")
        node = borders.find(tag)
        if node is None:
            node = OxmlElement(f"w:{edge}")
            borders.append(node)
        node.set(qn("w:val"), "single")
        node.set(qn("w:sz"), size)
        node.set(qn("w:space"), "0")
        node.set(qn("w:color"), color)


def fixed_table(table, widths):
    table.autofit = False
    table.alignment = WD_TABLE_ALIGNMENT.LEFT
    tbl_pr = table._tbl.tblPr
    tbl_w = tbl_pr.first_child_found_in("w:tblW")
    if tbl_w is None:
        tbl_w = OxmlElement("w:tblW")
        tbl_pr.append(tbl_w)
    tbl_w.set(qn("w:w"), str(sum(widths)))
    tbl_w.set(qn("w:type"), "dxa")
    indent = tbl_pr.first_child_found_in("w:tblInd")
    if indent is None:
        indent = OxmlElement("w:tblInd")
        tbl_pr.append(indent)
    indent.set(qn("w:w"), "120")
    indent.set(qn("w:type"), "dxa")
    for ix, col in enumerate(table._tbl.tblGrid.gridCol_lst):
        col.set(qn("w:w"), str(widths[ix]))
    for row in table.rows:
        for ix, cell in enumerate(row.cells):
            set_cell_width(cell, widths[ix])
            set_cell_margins(cell)
            cell.vertical_alignment = WD_CELL_VERTICAL_ALIGNMENT.TOP


def keep_with_next(paragraph):
    paragraph.paragraph_format.keep_with_next = True


def add_text(doc, text, after=6, before=0, bold_prefix=None):
    p = doc.add_paragraph()
    p.paragraph_format.space_before = Pt(before)
    p.paragraph_format.space_after = Pt(after)
    p.paragraph_format.line_spacing = 1.10
    if bold_prefix and text.startswith(bold_prefix):
        set_font(p.add_run(bold_prefix), bold=True)
        set_font(p.add_run(text[len(bold_prefix):]))
    else:
        set_font(p.add_run(text))
    return p


def add_bullet(doc, text):
    p = doc.add_paragraph(style="List Bullet")
    p.paragraph_format.space_after = Pt(4)
    p.paragraph_format.line_spacing = 1.167
    set_font(p.add_run(text))
    return p


def add_heading(doc, text, level=1):
    p = doc.add_paragraph(style=f"Heading {level}")
    p.paragraph_format.keep_with_next = True
    p.paragraph_format.space_before = Pt({1: 16, 2: 12, 3: 8}.get(level, 8))
    p.paragraph_format.space_after = Pt({1: 8, 2: 6, 3: 4}.get(level, 4))
    set_font(p.add_run(text), size={1: 16, 2: 13, 3: 12}.get(level, 12), color=BLUE if level < 3 else DARK_BLUE, bold=True)
    return p


def add_callout(doc, title, text, fill=PALE_GOLD):
    table = doc.add_table(rows=1, cols=1)
    fixed_table(table, [9360])
    cell = table.cell(0, 0)
    shade(cell, fill)
    set_cell_border(cell, color="D7DBE2")
    p = cell.paragraphs[0]
    p.paragraph_format.space_after = Pt(2)
    set_font(p.add_run(title), size=10.5, color=DARK_BLUE, bold=True)
    p2 = cell.add_paragraph()
    p2.paragraph_format.space_after = Pt(0)
    p2.paragraph_format.line_spacing = 1.10
    set_font(p2.add_run(text), size=10.5)
    doc.add_paragraph().paragraph_format.space_after = Pt(2)


def set_row_cant_split(row):
    tr_pr = row._tr.get_or_add_trPr()
    if tr_pr.find(qn("w:cantSplit")) is None:
        tr_pr.append(OxmlElement("w:cantSplit"))


def repeat_table_header(row):
    tr_pr = row._tr.get_or_add_trPr()
    if tr_pr.find(qn("w:tblHeader")) is None:
        tr_pr.append(OxmlElement("w:tblHeader"))


def add_question_box(doc, prompt="Мои вопросы / заметки", lines=3):
    table = doc.add_table(rows=1, cols=1)
    fixed_table(table, [9360])
    set_row_cant_split(table.rows[0])
    cell = table.cell(0, 0)
    shade(cell, "F8FAFC")
    set_cell_border(cell, color="B8C5D6")
    p = cell.paragraphs[0]
    p.paragraph_format.space_after = Pt(2)
    set_font(p.add_run(prompt), size=10.5, color=BLUE, bold=True)
    for _ in range(lines):
        line = cell.add_paragraph()
        line.paragraph_format.space_after = Pt(3)
        set_font(line.add_run("________________________________________________________________________________"), size=9.5, color="AAB4C2")
    doc.add_paragraph().paragraph_format.space_after = Pt(4)


def add_table(doc, headers, rows, widths, font_size=9.5):
    table = doc.add_table(rows=1, cols=len(headers))
    fixed_table(table, widths)
    repeat_table_header(table.rows[0])
    for ci, text in enumerate(headers):
        cell = table.rows[0].cells[ci]
        shade(cell, PALE_BLUE)
        set_cell_border(cell)
        p = cell.paragraphs[0]
        p.paragraph_format.space_after = Pt(0)
        set_font(p.add_run(text), size=font_size, color=INK, bold=True)
    for values in rows:
        row = table.add_row()
        set_row_cant_split(row)
        for ci, text in enumerate(values):
            cell = row.cells[ci]
            set_cell_width(cell, widths[ci])
            set_cell_margins(cell)
            set_cell_border(cell)
            p = cell.paragraphs[0]
            p.paragraph_format.space_after = Pt(0)
            p.paragraph_format.line_spacing = 1.05
            set_font(p.add_run(text), size=font_size)
    doc.add_paragraph().paragraph_format.space_after = Pt(4)
    return table


def create_decimal_numbering(doc):
    numbering = doc.part.numbering_part.element
    abstract_ids = [int(node.get(qn("w:abstractNumId"))) for node in numbering.findall(qn("w:abstractNum"))]
    num_ids = [int(node.get(qn("w:numId"))) for node in numbering.findall(qn("w:num"))]
    abstract_id = max(abstract_ids, default=0) + 1
    num_id = max(num_ids, default=0) + 1

    abstract = OxmlElement("w:abstractNum")
    abstract.set(qn("w:abstractNumId"), str(abstract_id))
    multi = OxmlElement("w:multiLevelType")
    multi.set(qn("w:val"), "singleLevel")
    abstract.append(multi)

    lvl = OxmlElement("w:lvl")
    lvl.set(qn("w:ilvl"), "0")
    start = OxmlElement("w:start")
    start.set(qn("w:val"), "1")
    lvl.append(start)
    num_fmt = OxmlElement("w:numFmt")
    num_fmt.set(qn("w:val"), "decimal")
    lvl.append(num_fmt)
    lvl_text = OxmlElement("w:lvlText")
    lvl_text.set(qn("w:val"), "%1.")
    lvl.append(lvl_text)
    suff = OxmlElement("w:suff")
    suff.set(qn("w:val"), "tab")
    lvl.append(suff)
    lvl_jc = OxmlElement("w:lvlJc")
    lvl_jc.set(qn("w:val"), "right")
    lvl.append(lvl_jc)
    p_pr = OxmlElement("w:pPr")
    tabs = OxmlElement("w:tabs")
    tab = OxmlElement("w:tab")
    tab.set(qn("w:val"), "num")
    tab.set(qn("w:pos"), "720")
    tabs.append(tab)
    p_pr.append(tabs)
    ind = OxmlElement("w:ind")
    ind.set(qn("w:left"), "720")
    ind.set(qn("w:hanging"), "360")
    p_pr.append(ind)
    lvl.append(p_pr)
    abstract.append(lvl)
    numbering.append(abstract)

    num = OxmlElement("w:num")
    num.set(qn("w:numId"), str(num_id))
    abstract_ref = OxmlElement("w:abstractNumId")
    abstract_ref.set(qn("w:val"), str(abstract_id))
    num.append(abstract_ref)
    numbering.append(num)
    return num_id


QUESTION_NUM_ID = None


def add_questions(doc, items):
    for item in items:
        p = doc.add_paragraph()
        p_pr = p._p.get_or_add_pPr()
        num_pr = OxmlElement("w:numPr")
        ilvl = OxmlElement("w:ilvl")
        ilvl.set(qn("w:val"), "0")
        num_id = OxmlElement("w:numId")
        num_id.set(qn("w:val"), str(QUESTION_NUM_ID))
        num_pr.append(ilvl)
        num_pr.append(num_id)
        p_pr.append(num_pr)
        p.paragraph_format.space_after = Pt(4)
        p.paragraph_format.line_spacing = 1.12
        set_font(p.add_run(item))


doc = Document()
QUESTION_NUM_ID = create_decimal_numbering(doc)
section = doc.sections[0]
section.top_margin = Inches(0.8)
section.bottom_margin = Inches(0.8)
section.left_margin = Inches(0.8)
section.right_margin = Inches(0.8)
section.header_distance = Inches(0.35)
section.footer_distance = Inches(0.35)

normal = doc.styles["Normal"]
normal.font.name = "Calibri"
normal._element.rPr.rFonts.set(qn("w:ascii"), "Calibri")
normal._element.rPr.rFonts.set(qn("w:hAnsi"), "Calibri")
normal.font.size = Pt(11)
normal.font.color.rgb = RGBColor.from_string(INK)
normal.paragraph_format.space_after = Pt(6)
normal.paragraph_format.line_spacing = 1.10

for name, size, color in [("Heading 1", 16, BLUE), ("Heading 2", 13, BLUE), ("Heading 3", 12, DARK_BLUE)]:
    style = doc.styles[name]
    style.font.name = "Calibri"
    style._element.rPr.rFonts.set(qn("w:ascii"), "Calibri")
    style._element.rPr.rFonts.set(qn("w:hAnsi"), "Calibri")
    style.font.size = Pt(size)
    style.font.color.rgb = RGBColor.from_string(color)
    style.font.bold = True

header = section.header.paragraphs[0]
header.alignment = WD_ALIGN_PARAGRAPH.RIGHT
set_font(header.add_run("AI-наставник | рабочая тетрадь проекта"), size=8.5, color=MUTED)
footer = section.footer.paragraphs[0]
footer.alignment = WD_ALIGN_PARAGRAPH.RIGHT
set_font(footer.add_run("Рабочий документ — 21 июля 2026"), size=8.5, color=MUTED)

# Title page
p = doc.add_paragraph()
p.paragraph_format.space_before = Pt(12)
p.paragraph_format.space_after = Pt(3)
set_font(p.add_run("РАБОЧАЯ ТЕТРАДЬ"), size=10, color=MUTED, bold=True)
p = doc.add_paragraph()
p.paragraph_format.space_after = Pt(6)
set_font(p.add_run("MVP AI-наставника"), size=28, color=INK, bold=True)
p = doc.add_paragraph()
p.paragraph_format.space_after = Pt(18)
set_font(p.add_run("Зафиксированное видение, распределение работ и вопросы для детализации реализации"), size=13, color=MUTED)

add_table(doc,
          ["Раздел", "Результат"],
          [("Фокус сейчас", "Уточнить бизнес-правила, данные и уровень готовности каждого блока"),
           ("Команда", "Senior направляет; middle и junior реализуют; PM ведёт клиента и backlog")],
          [3000, 6360], font_size=10)

add_callout(doc, "Как пользоваться документом", "После каждого крупного блока есть поле «Мои вопросы / заметки». Пишите туда уточнения, решения заказчика или сомнения. Затем пришлите мне этот Word-файл или вставьте фрагмент текста — я помогу разобрать каждый пункт и обновить план.", fill=PALE_BLUE)

add_heading(doc, "1. Зафиксированное видение заказчика", 1)
add_callout(doc, "Не обсуждаем заново", "Проект одновременно включает AI-наставника и цифровую систему развития сотрудников. Это не выбор «или/или». К первой версии оба контура должны существовать и работать; различаться может только глубина и степень готовности отдельных функций.", fill=PALE_BLUE)

add_heading(doc, "1.1. Что создаём", 2)
for item in [
    "Не чат-бот и не перенос курса в AI, а личный цифровой наставник на пути от первого рабочего дня до уровня эксперта.",
    "AI знает уровень, историю обучения, результаты практики, сильные и слабые стороны, типичные ошибки, цели и стандарты компании.",
    "AI объясняет, проверяет понимание, задаёт вопросы, даёт задания, анализирует ошибки, рекомендует следующий шаг и напоминает стандарты.",
    "AI не заменяет HR, мастера и руководителя; финальная оценка физической работы остаётся за человеком.",
]:
    add_bullet(doc, item)

add_heading(doc, "1.2. Два обязательных контура", 2)
add_table(doc,
          ["Контур", "Что обязано присутствовать в первой версии"],
          [("AI-наставник", "Ответы по базе знаний; проверка понимания; вопросы и задания; рекомендации; фиксация диалога и ошибок"),
           ("Система развития", "Траектория; уроки и тесты; практика и оценки; матрица навыков; текущий уровень; HR-карточка; зоны риска")],
          [2500, 6860], font_size=10)

add_heading(doc, "1.3. Уже согласованные результаты", 2)
for item in [
    "Сократить срок адаптации и количество производственных ошибок.",
    "Сделать обучение независимым от конкретного HR или наставника и обеспечить единый стандарт.",
    "Сохранить знания компании и сделать их доступными сотрудникам.",
    "Дать сотруднику понятную траекторию и ежедневный следующий шаг.",
    "Дать HR цифровую карточку, реальный прогресс, слабые темы, риски и рекомендации AI.",
    "Дать руководителю возможность быстро понять состояние любого сотрудника и причину застревания.",
    "Использовать мобильный интерфейс сотрудника и веб-интерфейс HR/руководителя; конкретный канал уточняется после сценариев.",
]:
    add_bullet(doc, item)
add_question_box(doc, "Мои вопросы к Codex по зафиксированному видению")

add_heading(doc, "2. Работы для команды сейчас", 1)
add_text(doc, "Команда параллельно начинает оба обязательных контура. До получения реальных данных используется ограниченный тестовый набор, чтобы не зашивать в код неподтверждённые правила.")

add_heading(doc, "2.1. Задачи middle", 2)
add_table(doc,
          ["Задача", "Проверяемый результат", "Граница задачи"],
          [("Каркас приложения", "Go backend + Next.js frontend; README, .env.example, линтеры, тесты, локальный запуск", "Без production-развёртывания"),
           ("Контур развития", "Профиль сотрудника → текущий этап → навыки → следующий шаг; HR видит цифровую карточку", "Пока на обезличенных fixtures"),
           ("Контур AI", "Мини-RAG на 10–20 материалах: вопрос → найденный фрагмент → ответ со ссылкой → запись диалога", "Обязателен безопасный ответ «данных недостаточно»"),
           ("Контракты и роли", "Типы данных, API, mock-вход и проверка прав сотрудника/HR/администратора", "Контракты согласует senior"),
           ("Сквозная демонстрация", "Сотрудник задаёт вопрос и видит следующий шаг; HR видит вопрос, прогресс и риск", "Два контура работают вместе")],
          [2200, 4300, 2860])
add_question_box(doc, "Мои вопросы к задачам middle")

add_heading(doc, "2.2. Задачи junior", 2)
add_table(doc,
          ["Задача", "Проверяемый результат", "Зачем это нужно"],
          [("Словарь и реестр данных", "Роли, этапы, коэффициенты, навыки, задания, статусы; поле, источник и владелец", "Основа модели данных"),
           ("Тестовые сотрудники", "8–10 обезличенных историй: норма, просрочка, переделка, слабый навык, переход уровня", "Проверка контура развития"),
           ("Тестовая база знаний", "Каталог 10–20 материалов с темой, этапом, навыком, версией и источником", "Основа первого RAG"),
           ("Набор вопросов к AI", "30 реальных или реалистичных вопросов с ожидаемым источником и допустимым ответом", "Проверка качества AI"),
           ("Интерфейсы и QA", "Мобильные экраны AI/траектории; HR-карточка; сценарии ручной проверки обоих контуров", "Общая приёмка")],
          [2200, 4300, 2860])
add_question_box(doc, "Мои вопросы к задачам junior")

add_heading(doc, "2.3. Что оставить ограниченным на первом проходе", 2)
for item in ["полную автоматическую загрузку всех материалов — сначала небольшой контролируемый набор;", "автоматическую оценку качества физической работы по фото/видео;", "сложные прогнозы и BI-аналитику;", "миграцию всей исторической базы и промышленное масштабирование;", "интеграции без доступов и реальных примеров данных."]:
    add_bullet(doc, item)
add_question_box(doc)

add_heading(doc, "3. Интервью с заказчиком: как вести встречу", 1)
add_text(doc, "Просите не абстрактные ответы, а реальный последний случай. Пусть заказчик проведёт вас по пути одного сотрудника: где он учится, какие таблицы заполняют, кто оценивает практику, что происходит при задержке и как HR добивается нужной практики.")
add_table(doc,
          ["Не спрашиваем заново", "Что действительно уточняем"],
          [("Нужен ли AI-наставник", "Какие вопросы он закрывает в первой версии и по каким источникам"),
           ("Нужен ли трек развития", "Точные этапы, навыки, оценки, переходы и причины застревания"),
           ("Нужна ли HR-карточка", "Поля карточки, права доступа, риски и рекомендации"),
           ("Нужны ли оба контура", "Какой уровень готовности: надёжно / beta / прототип для каждой функции"),
           ("Нужна ли база знаний", "Состав, владелец, версии, доступы и правила обновления")],
          [2600, 6760], font_size=10)
add_question_box(doc, "Мои вопросы к формату встречи")

sections = [
    ("3.1. Граница первой версии и критерии качества", [
        "Какие функции к первой сдаче должны быть надёжными для ежедневной работы, а какие допустимы в beta-качестве?",
        "Кто первые пользователи: кандидаты, участники практикума или уже принятые сотрудники?",
        "Сколько людей и сколько филиалов входит в первый пилот?",
        "Какой процент типовых вопросов AI должен закрывать без участия HR?",
        "За какое время HR должен понимать состояние сотрудника по карточке?",
        "Кто принимает финальное решение о готовности первой версии?"
    ]),
    ("3.2. Путь сотрудника и дорожная карта", [
        "Покажите «Приложение 1 — дорожная карта»: какие этапы существуют официально?",
        "Каковы условия входа и выхода из каждого этапа?",
        "Что именно означают комплекты К2.1, К3.1 и следующие элементы?",
        "Как связаны навыки, этапы и коэффициенты 0 / 1,05 / 1,1 / 1,15 / 1,2?",
        "Срок этапа — обязательный норматив или ориентир?",
        "Что происходит при провале, переделке, паузе или повторном открытии этапа?",
        "Кто принимает решение о переходе на следующий уровень?"
    ]),
    ("3.3. Роли и права", [
        "Какие роли реально нужны: кандидат, стажёр, сотрудник, куратор, мастер, HR, планировщик, руководитель, администратор?",
        "Для каждой роли: что она видит, что создаёт, что может исправить и что подтверждает?",
        "Видит ли HR переписку сотрудника с AI? А мастер?",
        "Может ли один человек иметь несколько ролей?",
        "Кто замещает отсутствующего проверяющего?"
    ]),
    ("3.4. Практика и производственный план", [
        "Где сейчас живёт производственный план и кто его владелец?",
        "Можно ли получить выгрузку, API или хотя бы регулярный файл?",
        "Как определяется, на какую машину и к какому мастеру поставить сотрудника?",
        "Можно ли в MVP вручную связать работу с нужным навыком?",
        "Как HR формулирует планировщику запрос на нужную практику?",
        "Что является доказательством практики: отметка мастера, чек-лист, фото, видео или факт заказа?",
        "Как оформляется переделка и кто подтверждает качество?"
    ]),
    ("3.5. Данные и источники", [
        "Покажите все Google-таблицы HR и скажите, какая из них является источником истины.",
        "Кто владелец каждого источника и кто его обновляет?",
        "Какие поля обязательны и как часто данные меняются?",
        "Сколько исторических данных нужно переносить в пилот?",
        "Какие данные нельзя видеть сотруднику, мастеру или руководителю?",
        "Можно ли передать 3–5 обезличенных историй сотрудников для тестирования?"
    ]),
    ("3.6. AI и база знаний", [
        "Какие 20–30 реальных вопросов сотрудники задавали за последний месяц?",
        "Какие категории вопросов AI обязан закрывать уже в первой версии?",
        "Какие источники считаются официальными и кто утверждает их обновления?",
        "Должен ли AI указывать источник или таймкод?",
        "Что должен сделать AI, если надёжного ответа нет?",
        "Когда вопрос обязательно передаётся мастеру или HR?",
        "Разрешено ли отправлять внутренние материалы внешней AI-модели и кто видит историю диалога?"
    ]),
    ("3.7. Учёт времени и уведомления", [
        "Для чего заказчику нужен учёт прихода/ухода именно в этой системе?",
        "Есть ли уже другая система учёта рабочего времени?",
        "Что считается опозданием и как обрабатываются выезды, разные локации и незакрытые смены?",
        "Кто исправляет отметку и нужна ли история исправлений?",
        "Какие события требуют уведомления, кому и в какой канал?",
        "Есть ли ограничения по времени отправки напоминаний?"
    ]),
]

for title, questions in sections:
    add_heading(doc, title, 2)
    add_questions(doc, questions)
    add_question_box(doc, "Мои вопросы / ответы заказчика / решение")

add_heading(doc, "4. Use cases и уровень готовности", 1)
add_text(doc, "Оба основных направления входят в первую версию. Для каждого сценария фиксируется не «делаем / не делаем», а уровень готовности: A — надёжно для пилота; B — рабочая beta с ручной подстраховкой; C — демонстрационный прототип.")
use_cases = [
    ("UC-01", "Сотрудник задаёт вопрос; AI отвечает по утверждённым материалам и показывает источник", "A"),
    ("UC-02", "Если данных недостаточно, AI честно сообщает об этом и передаёт вопрос человеку", "A"),
    ("UC-03", "AI проверяет понимание и сохраняет результат", "B"),
    ("UC-04", "AI рекомендует следующий шаг на основе этапа, ошибок и практики", "B"),
    ("UC-05", "Сотрудник видит текущий этап, навыки, прогресс и следующий шаг", "A"),
    ("UC-06", "HR видит цифровую карточку сотрудника и причину застревания", "A"),
    ("UC-07", "Мастер подтверждает практику, ошибку или переделку; оценка остаётся человеческой", "A"),
    ("UC-08", "HR переводит сотрудника на следующий этап с сохранением истории", "A"),
    ("UC-09", "Сотрудник отправляет фото/видеоотчёт по практическому заданию", "B"),
    ("UC-10", "Система напоминает о сроке, слабом навыке или недостающей практике", "B"),
    ("UC-11", "HR формирует планировщику запрос на нужный тип практики", "B"),
    ("UC-12", "Система связывает производственный план с нужными навыками сотрудников", "C"),
    ("UC-13", "Сотрудник фиксирует приход/уход; HR исправляет отметку с причиной", "B"),
    ("UC-14", "Руководитель видит агрегированную картину развития команды", "B"),
    ("UC-15", "Администратор обновляет материалы и дорожную карту с версиями", "B"),
]
rows = [(a, b, c, "") for a, b, c in use_cases]
add_table(doc, ["ID", "Сценарий", "Уровень к первой версии", "Комментарий / критерий"], rows, [800, 4300, 1900, 2360], font_size=9)
add_question_box(doc, "Мои вопросы по use cases")

add_heading(doc, "5. Что получить по итогам встречи", 1)
for item in [
    "Подтверждение: AI-наставник и контур развития реализуются параллельно.",
    "Согласованный уровень A / B / C и критерии качества для каждого сценария.",
    "Матрица ролей и прав доступа.",
    "Карточки ключевых use cases: основной путь, исключения и критерии приёмки.",
    "Реестр источников данных, владельцев и переданных образцов.",
    "Список необходимых доступов: таблицы, LMS, производственный план, материалы.",
    "ФИО ответственного заказчика за решения и дату следующего согласования.",
]:
    add_bullet(doc, item)
add_callout(doc, "Следующий шаг после встречи", "PM фиксирует решения в backlog. Senior подтверждает модель и контракты. Middle подключает согласованную бизнес-логику к каркасу. Junior обновляет fixtures, интерфейсы и сценарии ручной проверки.", fill=PALE_BLUE)
add_question_box(doc, "Мой итог / что нужно уточнить у Codex дальше", lines=2)

doc.core_properties.title = "Рабочая тетрадь по MVP AI-наставника"
doc.core_properties.subject = "Распределение работ и интервью с заказчиком"
doc.core_properties.author = "Codex"
doc.save(OUT)
print(OUT)
