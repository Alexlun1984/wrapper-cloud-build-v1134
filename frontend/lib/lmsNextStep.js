const completedTestStatuses = new Set(["passed", "reviewed"]);

function lessonStep(course, lesson) {
  return {
    type: "lesson",
    eyebrow: "Следующий шаг · урок",
    title: lesson.title,
    description: `Продолжите курс «${course.title}». После обязательных уроков откроется тест.`,
    href: `/learning/${course.slug}#lesson-${lesson.id}`,
    actionLabel: "Перейти к уроку",
    courseId: course.courseId,
    entityId: lesson.id,
  };
}

function testStep(course, test) {
  const awaitingReview = test.status === "submitted";
  return {
    type: awaitingReview ? "test_review" : "test",
    eyebrow: awaitingReview ? "Следующий шаг · проверка теста" : "Следующий шаг · тест",
    title: test.title,
    description: awaitingReview
      ? "Ответы отправлены. Дождитесь проверки результата перед переходом к практике."
      : `Все обязательные уроки курса «${course.title}» завершены. Пройдите тест, чтобы продолжить.`,
    ...(awaitingReview ? { disabledLabel: "Ожидает проверки" } : {
      href: `/learning/${course.slug}#course-test`,
      actionLabel: "Перейти к тесту",
    }),
    courseId: course.courseId,
    entityId: test.id,
  };
}

function practiceStep(task) {
  if (!task) {
    return {
      type: "practice_pending",
      eyebrow: "Следующий шаг · практика",
      title: "Ожидайте назначения практики",
      description: "Учебная часть завершена. Практическое задание назначит наставник.",
      actionLabel: "",
      disabledLabel: "Ожидает назначения",
    };
  }
  return {
    type: "practice",
    eyebrow: "Следующий шаг · практика",
    title: task.title,
    description: "Учебная часть завершена. Перейдите к назначенному практическому заданию.",
    href: `/practice/${task.id}`,
    actionLabel: "Перейти к заданию",
    entityId: task.id,
    dueAt: task.dueAt,
    statusLabel: task.statusLabel,
  };
}

/**
 * Вычисляет рекомендацию LMS, не изменяя допуски, практику или коэффициент.
 * @param {{ courses?: Array<any> } | null | undefined} progress
 * @param {any=} nextPracticeTask
 */
export function deriveLmsNextStep(progress, nextPracticeTask = null) {
  for (const course of progress?.courses ?? []) {
    const nextLesson = course.lessons?.find(
      (lesson) => lesson.required && lesson.status !== "completed",
    );
    if (nextLesson) return lessonStep(course, nextLesson);

    const nextTest = course.tests?.find((test) => !completedTestStatuses.has(test.status));
    if (nextTest) return testStep(course, nextTest);
  }

  return practiceStep(nextPracticeTask);
}
