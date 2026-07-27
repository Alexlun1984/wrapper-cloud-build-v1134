import { DemoRole } from "@/lib/auth/demoAuth";
import { learningCourses } from "@/lib/learningContent";
import { learningMaterialHref, learningMaterials } from "@/lib/learningMaterials";

const profileEntry = { id: "profile", label: "Профиль", description: "Данные учётной записи и доступные разделы", href: "/profile", icon: "profile", keywords: ["аккаунт", "email", "выход", "роль"] };

const courseEntries = learningCourses.map((course) => ({
  id: `course-${course.slug}`,
  label: course.title,
  description: course.summary,
  href: `/learning/${course.slug}`,
  icon: "book",
  keywords: [...(course.tags ?? []), course.category].filter(Boolean),
}));

const materialEntries = learningMaterials
  .filter((material) => material.status !== "archived")
  .map((material) => ({
    id: `material-${material.id}`,
    label: material.title,
    description: material.courseTitle ? `Материал курса «${material.courseTitle}»` : material.summary,
    href: learningMaterialHref(material),
    icon: "book",
    keywords: [material.courseTitle, material.category, ...(material.tags ?? [])].filter(Boolean),
  }));

const catalogByRole = Object.freeze({
  [DemoRole.EMPLOYEE]: [
    { id: "my-stage", label: "Мой прогресс", description: "Текущий этап, коэффициент и статус практики", href: "/my-stage", icon: "stage", keywords: ["этап", "коэффициент", "риск", "заработано"] },
    { id: "my-practice", label: "Моя практика", description: "Журнал практических заданий и результаты проверок мастера", href: "/my-practice", icon: "history", keywords: ["задание", "проверка", "оценка", "мастер", "критерии"] },
    { id: "learning", label: "Обучение", description: "Курсы, уроки и тесты по этапам развития", href: "/learning", icon: "book", keywords: ["курс", "урок", "тест", "материал", "конспект"] },
    ...courseEntries,
    ...materialEntries,
    profileEntry,
  ],
  [DemoRole.MASTER]: [
    { id: "reviews", label: "Задания на проверку", description: "Работы сотрудников, ожидающие решения мастера", href: "/reviews", icon: "check", keywords: ["проверка", "оценка", "критерии", "практика", "фото"] },
    { id: "team", label: "Моя команда", description: "Состав команды и прогресс сотрудников филиала", href: "/team", icon: "users", keywords: ["сотрудники", "филиал", "команда", "прогресс"] },
    { id: "practice-requests-master", label: "Запросы практики", description: "Попросить HR назначить практику, если нет подходящего объекта", href: "/practice-requests", icon: "clock", keywords: ["запрос", "практика", "капот", "автомобиль", "объект"] },
    { id: "learning", label: "База обучения", description: "Курсы и материалы для подготовки команды", href: "/learning", icon: "book", keywords: ["курс", "урок", "материал"] },
    ...courseEntries,
    ...materialEntries,
    profileEntry,
  ],
  [DemoRole.HR]: [
    { id: "hr-employees", label: "Сотрудники", description: "Список сотрудников, зона риска и карточки развития", href: "/hr", icon: "users", keywords: ["список", "риск", "карточка", "команда", "поиск сотрудника"] },
    { id: "hr-new", label: "Добавить сотрудника", description: "Создать карточку нового сотрудника", href: "/hr/new", icon: "users", keywords: ["новый", "приём", "оформление", "анкета"] },
    { id: "hr-stages", label: "Этапы", description: "Каталог этапов развития и их порядок", href: "/hr/stages", icon: "stage", keywords: ["этап", "маршрут", "развитие"] },
    { id: "hr-skills", label: "Навыки и комплекты", description: "Справочник навыков и квалификационных комплектов", href: "/hr/skills", icon: "spark", keywords: ["навык", "комплект", "квалификация", "K3.1"] },
    { id: "hr-materials", label: "Учебные материалы", description: "Добавление материалов и новостей базы обучения", href: "/hr/materials", icon: "book", keywords: ["материал", "текст", "конспект", "документ", "новость", "добавить"] },
    { id: "hr-learning", label: "Курсы и уроки", description: "Структура курсов, уроков и тестов", href: "/hr/learning", icon: "stage", keywords: ["курс", "урок", "тест"] },
    { id: "hr-coefficients", label: "Коэффициенты", description: "Справочник коэффициентов 0…1.2 и история изменений", href: "/hr/coefficients", icon: "history", keywords: ["коэффициент", "ставка", "оплата", "заработано"] },
    { id: "practice-requests-hr", label: "Запросы практики", description: "Доска запросов от мастеров на назначение практики", href: "/practice-requests", icon: "clock", keywords: ["запрос", "практика", "капот", "автомобиль", "объект"] },
    { id: "audit", label: "Журнал действий", description: "Неизменяемый журнал изменений с автором и причиной", href: "/audit", icon: "history", keywords: ["аудит", "история", "изменения"] },
    { id: "hr-learning-catalog", label: "База обучения", description: "Курсы и материалы так, как их видит сотрудник", href: "/learning", icon: "book", keywords: ["курс", "материал"] },
    ...courseEntries,
    ...materialEntries,
    profileEntry,
  ],
});

function normalize(value) {
  return String(value).toLowerCase().trim();
}

export function searchSite(role, query, extraEntries = []) {
  const q = normalize(query);
  if (!q) return [];
  const entries = [...(catalogByRole[role] ?? []), ...extraEntries];
  return entries
    .map((entry) => {
      const label = normalize(entry.label);
      const haystack = normalize([entry.label, entry.description, ...(entry.keywords ?? [])].join(" "));
      if (label.startsWith(q)) return { entry, score: 0 };
      if (haystack.includes(q)) return { entry, score: 1 };
      return { entry, score: -1 };
    })
    .filter((item) => item.score >= 0)
    .sort((a, b) => a.score - b.score)
    .map((item) => item.entry);
}
