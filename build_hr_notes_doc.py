from docx import Document
from docx.shared import Inches, Pt, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.enum.table import WD_TABLE_ALIGNMENT, WD_CELL_VERTICAL_ALIGNMENT
from docx.oxml import OxmlElement
from docx.oxml.ns import qn

OUT = "HR_заметки_и_модель_развития_оклейщика.docx"

BLUE = "2E74B5"
DARK_BLUE = "1F4D78"
INK = "1F2933"
MUTED = "667085"
LIGHT = "F2F4F7"
PALE = "F4F6F9"

def set_font(run, name="Calibri", size=None, color=None, bold=None, italic=None):
    run.font.name = name
    run._element.rPr.rFonts.set(qn("w:ascii"), name)
    run._element.rPr.rFonts.set(qn("w:hAnsi"), name)
    if size is not None:
        run.font.size = Pt(size)
    if color:
        run.font.color.rgb = RGBColor.from_string(color)
    if bold is not None:
        run.bold = bold
    if italic is not None:
        run.italic = italic

def shade(cell, fill):
    tc_pr = cell._tc.get_or_add_tcPr()
    shd = OxmlElement("w:shd")
    shd.set(qn("w:fill"), fill)
    tc_pr.append(shd)

def set_cell_margins(cell, top=80, start=120, bottom=80, end=120):
    tc = cell._tc
    tcPr = tc.get_or_add_tcPr()
    tcMar = tcPr.first_child_found_in("w:tcMar")
    if tcMar is None:
        tcMar = OxmlElement("w:tcMar")
        tcPr.append(tcMar)
    for m, v in (("top", top), ("start", start), ("bottom", bottom), ("end", end)):
        node = tcMar.find(qn(f"w:{m}"))
        if node is None:
            node = OxmlElement(f"w:{m}")
            tcMar.append(node)
        node.set(qn("w:w"), str(v))
        node.set(qn("w:type"), "dxa")

def set_cell_width(cell, dxa):
    tcPr = cell._tc.get_or_add_tcPr()
    tcW = tcPr.find(qn("w:tcW"))
    if tcW is None:
        tcW = OxmlElement("w:tcW")
        tcPr.append(tcW)
    tcW.set(qn("w:w"), str(dxa))
    tcW.set(qn("w:type"), "dxa")

def fixed_table(table, widths):
    table.alignment = WD_TABLE_ALIGNMENT.LEFT
    table.autofit = False
    tblPr = table._tbl.tblPr
    tblW = tblPr.first_child_found_in("w:tblW")
    if tblW is not None:
        tblW.set(qn("w:w"), str(sum(widths)))
        tblW.set(qn("w:type"), "dxa")
    tblInd = OxmlElement("w:tblInd")
    tblInd.set(qn("w:w"), "120")
    tblInd.set(qn("w:type"), "dxa")
    tblPr.append(tblInd)
    grid = table._tbl.tblGrid
    for idx, col in enumerate(grid.gridCol_lst):
        col.set(qn("w:w"), str(widths[idx]))
    for row in table.rows:
        for i, cell in enumerate(row.cells):
            set_cell_width(cell, widths[i])
            set_cell_margins(cell)
            cell.vertical_alignment = WD_CELL_VERTICAL_ALIGNMENT.CENTER

def add_bullet(doc, text):
    p = doc.add_paragraph(style="List Bullet")
    p.paragraph_format.space_after = Pt(4)
    p.paragraph_format.line_spacing = 1.167
    set_font(p.add_run(text), size=11, color=INK)
    return p

def add_number(doc, text):
    p = doc.add_paragraph(style="List Number")
    p.paragraph_format.space_after = Pt(4)
    p.paragraph_format.line_spacing = 1.167
    set_font(p.add_run(text), size=11, color=INK)
    return p

def add_para(doc, text, bold_prefix=None):
    p = doc.add_paragraph()
    p.paragraph_format.space_after = Pt(6)
    p.paragraph_format.line_spacing = 1.10
    if bold_prefix and text.startswith(bold_prefix):
        set_font(p.add_run(bold_prefix), size=11, color=INK, bold=True)
        set_font(p.add_run(text[len(bold_prefix):]), size=11, color=INK)
    else:
        set_font(p.add_run(text), size=11, color=INK)
    return p

def add_heading(doc, text, level=1):
    p = doc.add_paragraph(style=f"Heading {level}")
    p.paragraph_format.keep_with_next = True
    set_font(p.add_run(text), size={1:16, 2:13, 3:12}[level], color=BLUE if level < 3 else DARK_BLUE, bold=True)
    return p

doc = Document()
section = doc.sections[0]
section.top_margin = Inches(1)
section.bottom_margin = Inches(1)
section.left_margin = Inches(1)
section.right_margin = Inches(1)
section.header_distance = Inches(0.492)
section.footer_distance = Inches(0.492)

styles = doc.styles
normal = styles["Normal"]
normal.font.name = "Calibri"
normal._element.rPr.rFonts.set(qn("w:ascii"), "Calibri")
normal._element.rPr.rFonts.set(qn("w:hAnsi"), "Calibri")
normal.font.size = Pt(11)
normal.font.color.rgb = RGBColor.from_string(INK)
normal.paragraph_format.space_after = Pt(6)
normal.paragraph_format.line_spacing = 1.10
for level, size, color, before, after in [(1,16,BLUE,12,8),(2,13,BLUE,12,6),(3,12,DARK_BLUE,8,4)]:
    st = styles[f"Heading {level}"]
    st.font.name = "Calibri"
    st._element.rPr.rFonts.set(qn("w:ascii"), "Calibri")
    st._element.rPr.rFonts.set(qn("w:hAnsi"), "Calibri")
    st.font.size = Pt(size)
    st.font.color.rgb = RGBColor.from_string(color)
    st.font.bold = True
    st.paragraph_format.space_before = Pt(before)
    st.paragraph_format.space_after = Pt(after)

# Quiet running footer
footer = section.footer.paragraphs[0]
footer.alignment = WD_ALIGN_PARAGRAPH.RIGHT
footer.paragraph_format.space_before = Pt(0)
set_font(footer.add_run("AI-наставник | рабочие заметки HR"), size=8.5, color=MUTED)

# Memo masthead
p = doc.add_paragraph()
p.paragraph_format.space_before = Pt(10)
p.paragraph_format.space_after = Pt(4)
set_font(p.add_run("РАБОЧИЙ КОНСПЕКТ"), size=10, color=MUTED, bold=True)

p = doc.add_paragraph()
p.paragraph_format.space_after = Pt(5)
set_font(p.add_run("Модель развития оклейщика"), size=23, color=INK, bold=True)

p = doc.add_paragraph()
p.paragraph_format.space_after = Pt(14)
set_font(p.add_run("Структурированные заметки после интервью с HR и выводы для проекта AI-наставника"), size=12, color=MUTED)

meta = doc.add_table(rows=3, cols=2)
fixed_table(meta, [2160, 7200])
meta_rows = [("Источник", "Рабочие заметки после разговора с HR"), ("Статус", "Черновая модель - требует сверки с дорожной картой и таблицами HR"), ("Назначение", "Уточнить процесс обучения, контрольные точки и требования к системе")]
for row, (label, value) in zip(meta.rows, meta_rows):
    shade(row.cells[0], LIGHT)
    for c in row.cells: c.vertical_alignment = WD_CELL_VERTICAL_ALIGNMENT.CENTER
    p0 = row.cells[0].paragraphs[0]; p0.paragraph_format.space_after = Pt(0)
    set_font(p0.add_run(label), size=10.5, color=INK, bold=True)
    p1 = row.cells[1].paragraphs[0]; p1.paragraph_format.space_after = Pt(0)
    set_font(p1.add_run(value), size=10.5, color=INK)

add_heading(doc, "Ключевой вывод", 1)
callout = doc.add_table(rows=1, cols=1)
fixed_table(callout, [9360])
shade(callout.cell(0,0), PALE)
cp = callout.cell(0,0).paragraphs[0]
cp.paragraph_format.space_after = Pt(0)
set_font(cp.add_run("Главная ценность будущей системы - вести сотрудника по дорожной карте: видеть его текущий этап, напоминать HR о сроках, определять недостающую практику и помогать связать обучение с производственным планом. Технические ответы AI по оклейке пока выглядят вторичной гипотезой."), size=11, color=INK, bold=True)

add_heading(doc, "1. Общая траектория сотрудника", 1)
add_para(doc, "Путь начинается с платного теоретического обучения и отбора кандидатов, затем проходит через практикум, трудоустройство, месячную адаптацию на реальных проектах и последовательное подтверждение навыков до уровня самостоятельного мастера.")

timeline = doc.add_table(rows=1, cols=3)
fixed_table(timeline, [2280, 2820, 4260])
for c, text in zip(timeline.rows[0].cells, ["Этап", "Ориентир по сроку", "Содержание и результат"]):
    shade(c, LIGHT)
    p = c.paragraphs[0]; p.paragraph_format.space_after = Pt(0); set_font(p.add_run(text), size=10.5, color=INK, bold=True)
for vals in [
    ("Теория", "около 1 недели", "Онлайн-платформа, поэтапные экзамены, отбор сильнейших кандидатов."),
    ("Практикум", "4-7 дней", "Техника безопасности, вопросы куратора, стенд, учебный автомобиль, экзамены."),
    ("Онбординг", "после приёма", "Правила работы, рабочий день, чаты, такси, обязанности, нормы поведения."),
    ("Адаптация", "около 1 месяца", "Работа с разными мастерами на реальных проектах и выход к самостоятельному выполнению изученного комплекта."),
    ("Испытательный срок", "ещё около 2 месяцев; иногда до 6", "Подтверждение изученных работ и комплекта К3.1; срок зависит и от доступности подходящих машин."),
]:
    row = timeline.add_row()
    for c, text in zip(row.cells, vals):
        p = c.paragraphs[0]; p.paragraph_format.space_after = Pt(0); set_font(p.add_run(text), size=10, color=INK)

add_heading(doc, "2. Предварительное обучение и практикум", 1)
add_heading(doc, "Теоретический этап", 2)
add_para(doc, "Кандидат предварительно изучает теоретическую часть на онлайн-платформе и сдаёт экзамены по этапам. Обучение в основном платное. По результатам отбирают наиболее сильных кандидатов для дальнейшего пути в компании.")
add_heading(doc, "Практикум", 2)
add_para(doc, "Практикум длится от четырёх до семи дней и часто проходит в группе. В нём участвуют куратор и штатный мастер-специалист.")
for t in ["повторение техники безопасности;", "вопросы и базовая проверка понимания со стороны куратора;", "отработка на учебном стенде;", "практика на учебном автомобиле по отдельным темам;", "итоговые экзамены и решение о трудоустройстве или рекомендации."]:
    add_bullet(doc, t)

add_heading(doc, "3. Приём в штат и первый месяц", 1)
add_para(doc, "После экзаменов кандидата могут принять на работу или рекомендовать. С этого момента он становится сотрудником и проходит полный организационный онбординг.")
for t in ["как открывать и закрывать рабочий день;", "производственные правила и техника безопасности;", "правила поведения и обязанности;", "рабочие чаты, взаимодействие с коллегами, организация такси и выездов."]:
    add_bullet(doc, t)
add_para(doc, "Далее сотрудник примерно месяц выезжает на реальные проекты: помогает разным мастерам, работает в разных локациях и знакомится с разными подходами. Работы могут идти в студии, у заказчика или в дилерском центре. В компании около 36 оклейщиков, и у каждого свои приёмы.")
add_para(doc, "Ожидаемый результат через месяц: сотрудник способен самостоятельно выполнить комплект работ, который проходил на обучении.", "Ожидаемый результат через месяц: ")

add_heading(doc, "4. Контрольные точки и квалификация", 1)
add_heading(doc, "Испытательный срок", 2)
add_para(doc, "Следующая контрольная точка наступает ориентировочно через два месяца после первого месяца адаптации. По представлению HR сотрудник должен подтвердить всё, чему обучался за первые дни практикума, а также выполнить К3.1: К2.1 плюс оклейку целого капота.")
add_para(doc, "Фактический срок может растянуться до шести месяцев. Причина может быть не только в уровне сотрудника: нужная практика зависит от того, какие автомобили и задачи реально появляются в плане.")
add_heading(doc, "Коэффициенты", 2)
coef = doc.add_table(rows=1, cols=2)
fixed_table(coef, [1800, 7560])
for c, text in zip(coef.rows[0].cells, ["Уровень", "Смысл по заметкам HR"]):
    shade(c, LIGHT)
    p=c.paragraphs[0]; p.paragraph_format.space_after=Pt(0); set_font(p.add_run(text), size=10.5, color=INK, bold=True)
for vals in [
    ("0", "Студент или начинающий сотрудник: обучение, практика, работа под сопровождением."),
    ("1,05", "Ориентир после года работы: самостоятельное выполнение базовых работ, переход к более сложным задачам."),
    ("1,1", "Уровень 1,05 плюс работа с премиальным сегментом; качественная оклейка автомобиля целиком."),
    ("1,15", "Премиальный сегмент и способность брать учеников, направлять их в работе."),
    ("1,2", "Экспертный уровень: способен выполнять любые виды оклейки.")
]:
    row=coef.add_row()
    for c,text in zip(row.cells,vals):
        p=c.paragraphs[0]; p.paragraph_format.space_after=Pt(0); set_font(p.add_run(text), size=10, color=INK)
add_para(doc, "Точные критерии и последовательность навыков нужно сверить с «Приложением 1 - дорожная карта».", "Важно: ")

add_heading(doc, "5. Роли и планирование практики", 1)
add_heading(doc, "Кто участвует", 2)
for t in ["HR: ведёт траекторию сотрудника, следит за сроками, взаимодействует с планировщиком;", "куратор: сопровождает практикум и проверяет базовые знания;", "мастер: передаёт практические приёмы и оценивает работу на месте;", "планировщик: формирует план работ и назначает людей на машины/проекты;", "сотрудник: проходит этапы, получает практику и подтверждает навыки."]:
    add_bullet(doc, t)
add_heading(doc, "Почему производственный план критичен", 2)
add_para(doc, "HR может влиять на планировщика, чтобы нужного сотрудника поставили на подходящую машину или элемент. Поэтому дорожная карта должна быть связана не только с обучением, но и с доступными работами на завтра.")
flow = doc.add_table(rows=1, cols=1)
fixed_table(flow, [9360])
shade(flow.cell(0,0), PALE)
fp=flow.cell(0,0).paragraphs[0]; fp.alignment=WD_ALIGN_PARAGRAPH.CENTER; fp.paragraph_format.space_after=Pt(0)
set_font(fp.add_run("Дорожная карта -> недостающий навык -> нужный тип работы/автомобиля -> запрос HR планировщику -> назначение -> практика -> подтверждение навыка"), size=10.5, color=INK, bold=True)

add_heading(doc, "6. Коммуникация и важное концептуальное уточнение", 1)
add_para(doc, "Технические вопросы сотрудники чаще решают лично или в чате оклейщиков. Основные темы чата - ТЗ, особенности конкретного клиентского заказа и вопрос «что делать с автомобилем». HR отдельно отметила, что оклейщики не очень часто обращаются с вопросами общего типа «как оклеить».")
add_para(doc, "Это меняет приоритеты AI-наставника: база знаний и помощник по регламентам полезны, но центральным сценарием на первом этапе, вероятно, должен стать трекер развития сотрудника и инструмент для HR, а не универсальный технический консультант.")

add_heading(doc, "7. Боли HR и требования к системе", 1)
for t in [
    "Автоматически формировать персональную дорожную карту: этап, освоенные навыки, следующий шаг и условия перехода.",
    "Напоминать о контрольных сроках: месяц адаптации, испытательный срок, задержки на этапе, проверка следующего коэффициента.",
    "Показывать, какой навык сотруднику нужно получить или подтвердить следующим.",
    "Помогать HR формулировать запрос планировщику: кому и какую практику нужно дать.",
    "Фиксировать подтверждение навыков и готовность к следующему уровню.",
    "Собрать разрозненные таблицы HR в единую картину по сотруднику."
]:
    add_bullet(doc, t)

add_heading(doc, "8. Что нужно уточнить дальше", 1)
for t in [
    "Получить и разобрать «Приложение 1 - дорожная карта».",
    "Посмотреть все Google Таблицы HR: состав, владельцы, источники данных, дублирование и регулярность обновления.",
    "Уточнить последовательность комплектов К2.1, К3.1 и следующих элементов, включая крылья.",
    "Зафиксировать критерии перехода между коэффициентами и роль срока: это обязательный минимум или средний ориентир.",
    "Определить, кто подтверждает навык и чем: чек-лист, оценка мастера, фото/видео, факт выполненного заказа или экзамен.",
    "Понять, как планировщик распределяет сотрудников по машинам и можно ли получать этот план автоматически.",
    "Провести отдельные короткие интервью с оклейщиками: какие вопросы действительно возникают и как они решаются сегодня.",
    "Уточнить критерии принятия решения о найме после практикума и различия ролей «студент», «стажёр», «сотрудник»."
]:
    add_number(doc, t)

add_heading(doc, "Как я понял модель проекта", 1)
add_para(doc, "На первом этапе стоит проектировать не «чат-бота, который объясняет оклейку», а цифровую систему сопровождения развития. Она должна объединить дорожную карту, сроки, фактическую практику, оценки мастеров и информацию из производственного плана. AI может помогать формулировать рекомендации, напоминания и краткие сводки, но решение о назначении, оценке и повышении остаётся за HR и мастерами.")

doc.core_properties.title = "Модель развития оклейщика - заметки HR"
doc.core_properties.subject = "Структурированные заметки и выводы для проекта AI-наставника"
doc.core_properties.author = "Codex"
doc.save(OUT)
print(OUT)
