const createdAt = "2026-07-24T00:00:00.000Z";

export function createDefaultLearningTests() {
  return [
    {
      id: "UQ-001",
      courseId: "COURSE-ORG",
      title: "Организация работы оклейщика",
      description: "Проверка правил организации работы и границ учебного результата.",
      passPercent: 80,
      maximumAttempts: 2,
      status: "published",
      version: 1,
      createdAt,
      updatedAt: createdAt,
      questions: [
        {
          id: "UQ-001-Q1",
          text: "Что делать сотруднику, если производственное требование непонятно?",
          position: 1,
          options: [
            { id: "UQ-001-Q1-A", text: "Уточнить требование у ответственного мастера" },
            { id: "UQ-001-Q1-B", text: "Продолжить работу по своему предположению" },
            { id: "UQ-001-Q1-C", text: "Скрыть затруднение до конца смены" },
          ],
          correctOptionId: "UQ-001-Q1-A",
        },
        {
          id: "UQ-001-Q2",
          text: "Что означает успешный результат учебного теста?",
          position: 2,
          options: [
            { id: "UQ-001-Q2-A", text: "Автоматическое изменение коэффициента" },
            { id: "UQ-001-Q2-B", text: "Результат проверки знаний без автоматического допуска к работе" },
            { id: "UQ-001-Q2-C", text: "Автоматическую практическую аттестацию" },
          ],
          correctOptionId: "UQ-001-Q2-B",
        },
      ],
    },
    {
      id: "UQ-007",
      courseId: "COURSE-SAFETY",
      title: "Безопасность и первая помощь",
      description: "Проверка базовых действий по безопасности и первой помощи.",
      passPercent: 100,
      maximumAttempts: 3,
      status: "published",
      version: 1,
      createdAt,
      updatedAt: createdAt,
      questions: [
        {
          id: "UQ-007-Q1",
          text: "Что является первым приоритетом перед оказанием первой помощи?",
          position: 1,
          options: [
            { id: "UQ-007-Q1-A", text: "Убедиться в безопасности места для себя и пострадавшего" },
            { id: "UQ-007-Q1-B", text: "Сразу переместить пострадавшего" },
            { id: "UQ-007-Q1-C", text: "Сначала оформить происшествие" },
          ],
          correctOptionId: "UQ-007-Q1-A",
        },
        {
          id: "UQ-007-Q2",
          text: "Заменяет ли успешный учебный тест допуск специалиста по охране труда?",
          position: 2,
          options: [
            { id: "UQ-007-Q2-A", text: "Да, всегда" },
            { id: "UQ-007-Q2-B", text: "Только при результате 100%" },
            { id: "UQ-007-Q2-C", text: "Нет, допуск остаётся отдельным решением" },
          ],
          correctOptionId: "UQ-007-Q2-C",
        },
      ],
    },
  ];
}

export function redactLearningTest(test) {
  return {
    ...test,
    questions: test.questions.map(({ correctOptionId: _correctOptionId, ...question }) => ({
      ...question,
      options: question.options.map((option) => ({ ...option })),
    })),
  };
}
