import Link from "next/link";
import { formatDateTime } from "@/lib/formatters";
import { Icon } from "./Icons";
import { Progress } from "./Progress";
import { getLearningMaterialBySourceKey, learningMaterialHref } from "@/lib/learningMaterials";

const courseStatusLabels = {
  not_started: "Не начат",
  in_progress: "В процессе",
  completed: "Уроки завершены",
};

const lessonStatusLabels = {
  not_started: "Не начат",
  viewed: "Просмотрен",
  completed: "Завершён",
};

const testStatusLabels = {
  not_started: "Не начат",
  submitted: "Ожидает проверки",
  reviewed: "Результат зафиксирован",
};

function statusTone(status) {
  if (status === "completed" || status === "reviewed") return "complete";
  if (status === "in_progress" || status === "viewed" || status === "submitted") return "progress";
  return "idle";
}

export function EmployeeLearningCard({ progress }) {
  const { summary, courses, policy } = progress;

  return (
    <section className="panel employee-learning-panel">
      <div className="section-heading employee-learning-heading">
        <div>
          <span className="eyebrow">Учебная траектория</span>
          <h2>Уроки и тесты</h2>
        </div>
        <span className="learning-source-badge">{progress.sourceVersion}</span>
      </div>

      <Progress value={summary.progressPercent} label="Завершение назначенных уроков" />

      <div className="employee-learning-summary" aria-label="Сводка обучения">
        <div><strong>{summary.assignedCourses}</strong><span>назначено курсов</span></div>
        <div><strong>{summary.completedLessons}/{summary.totalLessons}</strong><span>уроков завершено</span></div>
        <div><strong>{summary.testsRecorded}</strong><span>результатов тестов</span></div>
        <div><strong>{summary.testsAwaitingReview}</strong><span>ожидают проверки</span></div>
      </div>

      <div className="employee-learning-courses">
        {courses.map((course) => (
          <article className="employee-learning-course" key={course.courseId}>
            <div className="employee-learning-course-head">
              <div>
                <span className="eyebrow">{course.category}</span>
                <h3>{course.title}</h3>
              </div>
              <span className={`learning-progress-state learning-progress-${statusTone(course.status)}`}>
                {courseStatusLabels[course.status] ?? course.status}
              </span>
            </div>

            <div className="employee-learning-course-meta">
              <span>{course.completedLessons} из {course.totalLessons} уроков</span>
              <strong>{course.progressPercent}%</strong>
            </div>

            <div className="employee-learning-course-grid">
              <div className="employee-learning-lessons">
                <strong className="employee-learning-subtitle">Уроки</strong>
                <ul>
                  {course.lessons.map((lesson) => {
                    const material = getLearningMaterialBySourceKey(lesson.sourceMaterialKey);
                    return (
                    <li key={lesson.id}>
                      <span className={`learning-item-marker learning-item-${statusTone(lesson.status)}`}>
                        {lesson.status === "completed" ? <Icon name="check" size={13} /> : null}
                      </span>
                      <div>
                        {material ? (
                          <Link href={learningMaterialHref(material)}><strong>{lesson.title}</strong></Link>
                        ) : <strong>{lesson.title}</strong>}
                        <span>
                          {lessonStatusLabels[lesson.status] ?? lesson.status}
                          {lesson.completedAt ? ` · ${formatDateTime(lesson.completedAt)}` : ""}
                        </span>
                      </div>
                    </li>
                    );
                  })}
                </ul>
              </div>

              <div className="employee-learning-tests">
                <strong className="employee-learning-subtitle">Тесты</strong>
                {course.tests.map((test) => (
                  <div className="employee-learning-test" key={test.id}>
                    <div>
                      <span className={`learning-progress-state learning-progress-${statusTone(test.status)}`}>
                        {testStatusLabels[test.status] ?? test.status}
                      </span>
                      <strong>{test.title}</strong>
                    </div>
                    <dl>
                      <div><dt>Попыток</dt><dd>{test.attemptCount}</dd></div>
                      <div><dt>Результат</dt><dd>{test.scorePercent == null ? "—" : `${test.scorePercent}%`}</dd></div>
                    </dl>
                    {test.requiresSubjectMatterReview && (
                      <small>Ключ ответа и проходной балл ожидают согласования методиста.</small>
                    )}
                  </div>
                ))}
              </div>
            </div>

            <Link className="employee-learning-link" href={`/learning/${course.slug}`}>
              Открыть учебный материал <Icon name="arrow" size={15} />
            </Link>
          </article>
        ))}
      </div>

      <div className="learning-notice employee-learning-policy" role="note">
        <Icon name="alert" size={20} />
        <div>
          <strong>Учебный результат отделён от допуска</strong>
          <span>{policy.notice}</span>
        </div>
      </div>
    </section>
  );
}
