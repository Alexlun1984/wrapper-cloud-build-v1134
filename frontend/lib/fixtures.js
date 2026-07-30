export const employees = [
  {
    id: "EMP-TEST-001", name: "Анна Соколова", studio: "MSQ-01", personStatus: "сотрудник", role: "оклейщик",
    stage: "Организационный онбординг", stageStatus: "В работе", progress: 10, coefficient: "0", targetCoefficient: "1,05",
    plannedEnd: "20.08.2026", practice: "Не требуется", taskStatus: "Назначено", failedChecks: 0, shiftStatus: "Не открыта",
    risk: "safe", riskReason: "—", nextStep: "Открыть первый обязательный модуль", owner: "HR", scenario: "Новый сотрудник",
    readiness: false, skills: [{ name: "Безопасность и стандарты", state: "Назначено" }, { name: "Подготовка поверхности", state: "Не начато" }], attempts: [],
  },
  {
    id: "EMP-TEST-002", name: "Алексей Морозов", studio: "MSQ-01", personStatus: "стажёр", role: "оклейщик",
    stage: "Первый месяц адаптации", stageStatus: "В работе", progress: 68, coefficient: "0", targetCoefficient: "1,05",
    plannedEnd: "28.07.2026", practice: "Целый капот запланирован", taskStatus: "В работе", failedChecks: 0, shiftStatus: "Закрыта",
    risk: "safe", riskReason: "—", nextStep: "Выполнить практику «целый капот» 23.07", owner: "Сотрудник", scenario: "Идёт по плану",
    readiness: false, skills: [{ name: "Базовые элементы", state: "Подтверждено" }, { name: "Целый капот", state: "В работе" }, { name: "Самостоятельность", state: "Развивается" }],
    attempts: [{ date: "16.07.2026", task: "Базовая подготовка", result: "Подтверждено", reviewer: "MASTER-01" }],
  },
  {
    id: "EMP-TEST-003", name: "Дмитрий Волков", studio: "MSQ-01", personStatus: "стажёр", role: "оклейщик",
    stage: "Первый месяц адаптации", stageStatus: "Просрочен", progress: 82, coefficient: "0", targetCoefficient: "1,05",
    plannedEnd: "15.07.2026", practice: "Базовый комплект получен", taskStatus: "Отправлено", failedChecks: 0, shiftStatus: "Закрыта",
    risk: "high", riskReason: "Этап просрочен на 6 дней", nextStep: "Уточнить причину и согласовать новый план", owner: "HR", scenario: "Просрочил этап",
    readiness: false, skills: [{ name: "Базовые элементы", state: "На проверке" }, { name: "Соблюдение сроков", state: "Требует внимания" }], attempts: [],
  },
  {
    id: "EMP-TEST-004", name: "Илья Павлов", studio: "MSQ-01", personStatus: "стажёр", role: "оклейщик",
    stage: "Подготовка к K3.1", stageStatus: "Заблокирован", progress: 75, coefficient: "0", targetCoefficient: "1,05",
    plannedEnd: "25.07.2026", practice: "Не получена", taskStatus: "Назначено", failedChecks: 0, shiftStatus: "Закрыта",
    risk: "high", riskReason: "Нет подходящего объекта для практики «целый капот»", nextStep: "Запросить практику у планировщика", owner: "HR", scenario: "Не получил нужной практики",
    readiness: false, skills: [{ name: "Базовые элементы", state: "Подтверждено" }, { name: "Целый капот", state: "Нет практики" }, { name: "Самостоятельность", state: "В работе" }],
    attempts: [{ date: "11.07.2026", task: "Базовый комплект", result: "Подтверждено", reviewer: "MASTER-02" }],
  },
  {
    id: "EMP-TEST-005", name: "Сергей Орлов", studio: "MSQ-01", personStatus: "сотрудник", role: "оклейщик",
    stage: "Подтверждение K2.1", stageStatus: "Заблокирован", progress: 90, coefficient: "0", targetCoefficient: "1,05",
    plannedEnd: "29.07.2026", practice: "K2.1 получена", taskStatus: "Не пройдено", failedChecks: 2, shiftStatus: "Закрыта",
    risk: "high", riskReason: "Две проверки K2.1 не пройдены", nextStep: "Назначить разбор с наставником", owner: "HR", scenario: "Дважды не прошёл проверку",
    readiness: false, skills: [{ name: "Последовательность подготовки", state: "Требует развития" }, { name: "Обработка кромок", state: "Требует развития" }],
    attempts: [{ date: "08.07.2026", task: "K2.1", result: "Не пройдено", reviewer: "MASTER-01" }, { date: "16.07.2026", task: "K2.1", result: "Не пройдено", reviewer: "MASTER-01" }],
  },
  {
    id: "EMP-TEST-006", name: "Максим Кузнецов", studio: "MSQ-02", personStatus: "сотрудник", role: "оклейщик",
    stage: "Подтверждение K3.1", stageStatus: "Готов к проверке", progress: 95, coefficient: "1,05", targetCoefficient: "1,10",
    plannedEnd: "27.07.2026", practice: "Целый капот получен", taskStatus: "На проверке", failedChecks: 0, shiftStatus: "Закрыта",
    risk: "medium", riskReason: "Два наставника дали противоречивые оценки", nextStep: "Эскалировать старшему наставнику", owner: "HR", scenario: "Противоречивые оценки",
    readiness: false, skills: [{ name: "Целый капот", state: "Спорная оценка" }, { name: "Качество кромок", state: "Спорная оценка" }],
    attempts: [{ date: "20.07.2026", task: "K3.1", result: "Подтверждено", reviewer: "MASTER-02" }, { date: "20.07.2026", task: "K3.1", result: "Переделка", reviewer: "MASTER-03" }],
  },
  {
    id: "EMP-TEST-007", name: "Андрей Крылов", studio: "MSQ-01", personStatus: "сотрудник", role: "оклейщик",
    stage: "Работа на реальном проекте", stageStatus: "В работе", progress: 55, coefficient: "1,05", targetCoefficient: "1,10",
    plannedEnd: "05.08.2026", practice: "Премиальный сегмент запланирован", taskStatus: "В работе", failedChecks: 0, shiftStatus: "Не закрыта",
    risk: "watch", riskReason: "Смена от 20.07 не закрыта", nextStep: "Закрыть смену и подтвердить факт", owner: "Сотрудник", scenario: "Забыл закрыть смену",
    readiness: false, skills: [{ name: "Работа на реальном объекте", state: "В работе" }, { name: "Сменная дисциплина", state: "Требует внимания" }], attempts: [],
  },
  {
    id: "EMP-TEST-008", name: "Николай Фомин", studio: "MSQ-02", personStatus: "сотрудник", role: "оклейщик",
    stage: "Переход к 1,10", stageStatus: "Завершён", progress: 100, coefficient: "1,05", targetCoefficient: "1,10",
    plannedEnd: "24.07.2026", practice: "Премиальный автомобиль получен", taskStatus: "Подтверждено", failedChecks: 0, shiftStatus: "Закрыта",
    risk: "safe", riskReason: "—", nextStep: "Передать на решение о коэффициенте", owner: "HR", scenario: "Готов к следующему коэффициенту",
    readiness: true, skills: [{ name: "Премиальный сегмент", state: "Подтверждено" }, { name: "Самостоятельность", state: "Подтверждено" }],
    attempts: [{ date: "18.07.2026", task: "Премиальный сегмент", result: "Подтверждено", reviewer: "MASTER-03" }],
  },
  {
    id: "EMP-TEST-009", name: "Роман Беляев", studio: "MSQ-01", personStatus: "сотрудник", role: "оклейщик",
    stage: "Подтверждение K3.1", stageStatus: "В работе", progress: 88, coefficient: "1,05", targetCoefficient: "1,10",
    plannedEnd: "30.07.2026", practice: "Целый капот получен", taskStatus: "Переделка", failedChecks: 0, shiftStatus: "Закрыта",
    risk: "watch", riskReason: "Назначена локальная переделка правой кромки", nextStep: "Исправить дефект и отправить доказательство", owner: "Сотрудник", scenario: "Переделка после первой попытки",
    readiness: false, skills: [{ name: "Целый капот", state: "Переделка" }, { name: "Обработка кромок", state: "Требует внимания" }],
    attempts: [{ date: "21.07.2026", task: "K3.1", result: "Переделка", reviewer: "MASTER-02" }],
  },
  {
    id: "EMP-TEST-010", name: "Виктор Лебедев", studio: "MSQ-02", personStatus: "сотрудник", role: "наставник",
    stage: "Развитие наставничества", stageStatus: "В работе", progress: 40, coefficient: "1,15", targetCoefficient: "1,20",
    plannedEnd: "15.09.2026", practice: "Наставничество в процессе", taskStatus: "В работе", failedChecks: 0, shiftStatus: "Закрыта",
    risk: "safe", riskReason: "—", nextStep: "Провести разбор работы стажёра", owner: "Руководитель", scenario: "Опытный сотрудник без риска",
    readiness: false, skills: [{ name: "Обратная связь", state: "В работе" }, { name: "Наставничество", state: "В работе" }], attempts: [],
  },
];

export const practicalTasks = {
  "PT-2026-001": {
    id: "PT-2026-001", employeeId: "EMP-TEST-002", employeeName: "Алексей Морозов", kit: "K2.1", title: "Базовая подготовка поверхности",
    attempt: 1, status: "Закрыто", assignedAt: "14.07.2026", dueAt: "16.07.2026, 18:00", criteriaVersion: "K2.1-v1",
    reviewerId: "MASTER-01", reviewerName: "Александр Петров",
    evidence: [{ type: "image", label: "Подготовленная поверхность" }, { type: "image", label: "Контроль чистоты" }],
    criteria: [
      { id: "safe", label: "Рабочее место подготовлено безопасно", checked: true },
      { id: "surface", label: "Поверхность очищена и обезжирена", checked: true },
      { id: "control", label: "Выполнен визуальный контроль", checked: true },
    ],
    initialComment: "Подготовка выполнена по карте операции.",
    review: {
      id: "PT-2026-001-ASSESSMENT-1", decision: "accepted", score: 9, comment: "",
      reviewedAt: "2026-07-16T17:30:00+03:00", version: 2,
    },
  },
  "PT-2026-019": {
    id: "PT-2026-019", employeeId: "EMP-TEST-009", employeeName: "Роман Беляев", kit: "K3.1", title: "Оклейка целого капота",
    attempt: 2, status: "На проверке", assignedAt: "18.07.2026", dueAt: "23.07.2026, 18:00", criteriaVersion: "K3.1-v1",
    evidence: [{ type: "image", label: "Общий вид" }, { type: "image", label: "Левая кромка" }, { type: "image", label: "Правая кромка" }, { type: "video", label: "Процесс, 00:42" }],
    criteria: [
      { id: "safe", label: "Безопасность и подготовка рабочего места соблюдены", checked: true },
      { id: "surface", label: "Поверхность подготовлена по стандарту", checked: true },
      { id: "folds", label: "На рабочей поверхности нет складок и заломов", checked: false },
      { id: "edges", label: "Кромки обработаны по критериям K3.1", checked: true },
    ],
    initialComment: "На правой кромке виден залом. Нужна локальная переделка и повторная фотография.",
  },
  "PT-2026-002": {
    id: "PT-2026-002", employeeId: "EMP-TEST-002", employeeName: "Алексей Морозов", kit: "K3.1", title: "Учебная оклейка целого капота",
    attempt: 1, status: "Назначено", assignedAt: "20.07.2026", dueAt: "23.07.2026, 17:00", criteriaVersion: "K3.1-v1",
    evidence: [],
    criteria: [
      { id: "safe", label: "Безопасность и подготовка рабочего места соблюдены", checked: false },
      { id: "surface", label: "Поверхность подготовлена по стандарту", checked: false },
      { id: "folds", label: "На рабочей поверхности нет складок и заломов", checked: false },
      { id: "edges", label: "Кромки обработаны по критериям K3.1", checked: false },
    ],
    initialComment: "",
  },
  "PT-2026-020": {
    id: "PT-2026-020", employeeId: "EMP-TEST-004", employeeName: "Илья Павлов", kit: "K3.1", title: "Оклейка целого капота",
    attempt: 1, status: "На проверке", assignedAt: "22.07.2026", dueAt: "27.07.2026, 18:00", criteriaVersion: "K3.1-v1",
    reviewerId: "EMP-TEST-002", reviewerName: "Алексей Морозов",
    evidence: [{ type: "image", label: "Общий вид" }, { type: "image", label: "Левая кромка" }],
    criteria: [
      { id: "safe", label: "Безопасность и подготовка рабочего места соблюдены", checked: true },
      { id: "surface", label: "Поверхность подготовлена по стандарту", checked: true },
      { id: "folds", label: "На рабочей поверхности нет складок и заломов", checked: true },
      { id: "edges", label: "Кромки обработаны по критериям K3.1", checked: true },
    ],
    initialComment: "Работа выполнена, жду проверки наставника.",
  },
};

export const currentEmployee = employees.find((employee) => employee.id === "EMP-TEST-002");

export function getEmployee(id) {
  return employees.find((employee) => employee.id === id);
}

export function getPracticalTask(id) {
  return practicalTasks[id];
}

export function riskTone(employee) {
  return employee.risk === "safe" ? "safe" : employee.risk;
}
