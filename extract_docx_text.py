from docx import Document

PATHS = [
    "/Users/vladimirzharkin/Downloads/видение собственника.docx",
    "/Users/vladimirzharkin/Desktop/Wrapper/HR_заметки_и_модель_развития_оклейщика.docx",
]

for path in PATHS:
    print(f"\n===== {path} =====")
    document = Document(path)
    for paragraph in document.paragraphs:
        text = paragraph.text.strip()
        if text:
            print(text)
    for index, table in enumerate(document.tables, 1):
        print(f"\n[TABLE {index}]")
        for row in table.rows:
            print(" | ".join(cell.text.replace("\n", " / ") for cell in row.cells))
