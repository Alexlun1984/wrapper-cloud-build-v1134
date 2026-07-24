export const employeeLearningSourceVersion = "unicraft-2026-07-23";

const courseSeeds = [
  {
    id: "COURSE-ORG", slug: "work-organization", title: "Организация работы оклейщика",
    category: "Рабочие процессы", sourcePrefix: "02-work-organization",
    lessons: ["Производственные обязанности", "Организация дня", "Принципы и командная работа"],
    test: { id: "UQ-001", title: "Вопросы по организации работы", questionType: "open_response" },
  },
  {
    id: "COURSE-PROBATION", slug: "probation-and-practice", title: "Апробация и испытательный срок",
    category: "Траектория сотрудника", sourcePrefix: "08-probation",
    lessons: ["Первый практический день", "Контрольные дни", "Правила попыток"],
    test: { id: "UQ-020", title: "Выводы по контрольным дням", questionType: "reflection" },
  },
  {
    id: "COURSE-TOOLS", slug: "tools", title: "Рабочие инструменты",
    category: "Оснащение", sourcePrefix: "03-tools",
    lessons: ["Основной комплект", "Безопасная работа с инструментом", "Цифровой учёт"],
    test: { id: "UQ-006", title: "Проверка знаний об инструментах", questionType: "selection" },
  },
  {
    id: "COURSE-SAFETY", slug: "safety", title: "Техника безопасности и первая помощь",
    category: "Обязательный допуск", sourcePrefix: "04-safety",
    lessons: ["Безопасная работа", "Алгоритм первой помощи", "Аптечка"],
    test: { id: "UQ-007", title: "Проверка знаний по безопасности", questionType: "selection" },
  },
  {
    id: "COURSE-QUALITY", slug: "quality-standards", title: "Стандарты качества и оценки",
    category: "Контроль качества", sourcePrefix: "05-quality-standards",
    lessons: ["Качественная работа", "Справочник дефектов", "Отметка качества 1–5"],
    test: { id: "UQ-009", title: "Вопросы по стандартам качества", questionType: "open_response" },
  },
  {
    id: "COURSE-QUALIFICATION", slug: "qualification-and-mentoring", title: "Квалификации и внутреннее обучение",
    category: "Развитие", sourcePrefix: "07-qualification",
    lessons: ["Принципы обучения", "Форматы наставничества", "Переход между коэффициентами"],
    test: { id: "UQ-017", title: "Сравнение форматов обучения", questionType: "comparison" },
  },
];

const profiles = {
  "EMP-TEST-001": [["COURSE-ORG", 0, false], ["COURSE-SAFETY", 0, false]],
  "EMP-TEST-002": [["COURSE-ORG", 3, false, "reviewed", 82], ["COURSE-PROBATION", 2, true, "submitted"], ["COURSE-SAFETY", 1, false]],
  "EMP-TEST-003": [["COURSE-ORG", 2, true], ["COURSE-PROBATION", 1, false]],
  "EMP-TEST-004": [["COURSE-PROBATION", 2, true, "submitted"], ["COURSE-TOOLS", 1, false], ["COURSE-SAFETY", 1, false]],
  "EMP-TEST-005": [["COURSE-SAFETY", 2, true, "reviewed", 54], ["COURSE-TOOLS", 1, false]],
  "EMP-TEST-006": [["COURSE-SAFETY", 3, false, "reviewed", 91], ["COURSE-QUALITY", 2, true, "submitted"], ["COURSE-QUALIFICATION", 1, false]],
  "EMP-TEST-007": [["COURSE-ORG", 3, false, "reviewed", 88], ["COURSE-QUALITY", 1, false]],
  "EMP-TEST-008": [["COURSE-SAFETY", 3, false, "reviewed", 95], ["COURSE-QUALITY", 3, false, "reviewed", 92], ["COURSE-QUALIFICATION", 3, false, "reviewed", 86]],
  "EMP-TEST-009": [["COURSE-SAFETY", 3, false, "reviewed", 80], ["COURSE-QUALITY", 2, true, "submitted"]],
  "EMP-TEST-010": [["COURSE-ORG", 3, false, "reviewed", 88], ["COURSE-QUALIFICATION", 2, true]],
};

function buildCourse([courseId, completedCount, viewedNext, testStatus = "not_started", scorePercent]) {
  const seed = courseSeeds.find((course) => course.id === courseId);
  if (!seed) return null;
  const completedLessons = Math.min(Math.max(Number(completedCount) || 0, 0), seed.lessons.length);
  const lessons = seed.lessons.map((title, index) => {
    const completed = index < completedLessons;
    const viewed = !completed && viewedNext && index === completedLessons;
    return {
      id: `${seed.id}-LESSON-${String(index + 1).padStart(2, "0")}`,
      title,
      materialType: "text",
      required: true,
      status: completed ? "completed" : viewed ? "viewed" : "not_started",
      ...(completed || viewed ? { viewedAt: completed ? "2026-07-20T09:00:00+03:00" : "2026-07-23T14:30:00+03:00" } : {}),
      ...(completed ? { completedAt: "2026-07-20T09:20:00+03:00" } : {}),
      sourceMaterialKey: `${seed.sourcePrefix}:${String(index + 1).padStart(3, "0")}`,
    };
  });
  const test = {
    ...seed.test,
    status: testStatus,
    attemptCount: testStatus === "not_started" ? 0 : 1,
    requiresSubjectMatterReview: true,
    ...(testStatus !== "not_started" ? { submittedAt: "2026-07-23T15:00:00+03:00" } : {}),
    ...(testStatus === "reviewed" ? {
      scorePercent,
      reviewedAt: "2026-07-23T17:00:00+03:00",
      reviewedBy: "CONTENT-REVIEWER-01",
    } : {}),
  };
  const status = completedLessons === seed.lessons.length
    ? "completed"
    : completedLessons > 0 || viewedNext
      ? "in_progress"
      : "not_started";
  return {
    courseId: seed.id,
    slug: seed.slug,
    title: seed.title,
    category: seed.category,
    status,
    progressPercent: Math.floor((completedLessons * 100) / seed.lessons.length),
    completedLessons,
    totalLessons: seed.lessons.length,
    lessons,
    tests: [test],
    sourceVersion: employeeLearningSourceVersion,
  };
}

export function buildEmployeeLearningProgress(employeeId) {
  const profile = profiles[employeeId] ?? [["COURSE-ORG", 0, false], ["COURSE-SAFETY", 0, false]];
  const courses = profile.map(buildCourse).filter(Boolean);
  const totalLessons = courses.reduce((total, course) => total + course.totalLessons, 0);
  const completedLessons = courses.reduce((total, course) => total + course.completedLessons, 0);
  return {
    employeeId,
    summary: {
      assignedCourses: courses.length,
      completedCourses: courses.filter((course) => course.status === "completed").length,
      completedLessons,
      totalLessons,
      testsRecorded: courses.flatMap((course) => course.tests).filter((test) => test.status === "reviewed").length,
      testsAwaitingReview: courses.flatMap((course) => course.tests).filter((test) => test.status === "submitted").length,
      progressPercent: totalLessons ? Math.floor((completedLessons * 100) / totalLessons) : 0,
    },
    courses,
    policy: {
      passThresholdsConfigured: false,
      automaticWorkAdmission: false,
      automaticCoefficientChange: false,
      automaticRiskCreation: false,
      notice: "Результаты тестов показаны без автоматического вывода о допуске: ключи ответов и проходные баллы требуют согласования владельца учебного контента.",
    },
    sourceVersion: employeeLearningSourceVersion,
    version: 1,
    updatedAt: "2026-07-24T09:00:00+03:00",
  };
}
