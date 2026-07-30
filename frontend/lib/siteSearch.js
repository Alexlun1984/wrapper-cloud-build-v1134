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

const hrCatalogEntries = [
  { id: "hr-employees", label: "Сотрудники", description: "Список сотрудников, зона риска и карточки развития", href: "/hr", icon: "users", keywords: ["список", "риск", "карточка", "команда", "поиск сотрудника"] },
  { id: "hr-new", label: "Добавить сотрудника", description: "Создать карточку нового сотрудника", href: "/hr/new", icon: "users", keywords: ["новый", "приём", "оформление", "анкета"] },
  { id: "hr-stages", label: "Этапы", description: "Каталог этапов развития и их порядок", href: "/hr/stages", icon: "stage", keywords: ["этап", "маршрут", "развитие"] },
  { id: "hr-skills", label: "Навыки", description: "Навыки и квалификационные комплекты", href: "/hr/skills", icon: "spark", keywords: ["навыки и комплекты", "навык", "комплект", "квалификация", "K3.1"] },
  { id: "hr-materials", label: "Материалы", description: "Управление учебными материалами", href: "/hr/materials", icon: "book", keywords: ["учебные материалы", "материал", "текст", "конспект", "документ"] },
  { id: "hr-learning", label: "Курсы", description: "Структура курсов, уроков и тестов", href: "/hr/learning", icon: "stage", keywords: ["курсы и уроки", "курс", "урок", "тест"] },
  { id: "hr-coefficients", label: "Коэффициенты", description: "Справочник коэффициентов 0…1.2 и история изменений", href: "/hr/coefficients", icon: "history", keywords: ["коэффициент", "ставка", "оплата", "заработано"] },
  { id: "practice-requests-hr", label: "Запросы на практику", description: "Запросы наставников на задания", href: "/practice-requests", icon: "clock", keywords: ["запросы практики", "запрос", "практика", "капот", "автомобиль", "объект"] },
  { id: "audit", label: "Аудит", description: "Операционный журнал действий в рамках компетенций HR", href: "/audit", icon: "history", keywords: ["журнал действий", "аудит", "история", "изменения"] },
  { id: "hr-learning-catalog", label: "Каталог обучения", description: "Курсы глазами сотрудника", href: "/learning", icon: "book", keywords: ["база обучения", "курс", "материал"] },
  ...courseEntries,
  ...materialEntries,
  profileEntry,
];

const employeePersonalEntries = [
  { id: "my-stage", label: "Прогресс", description: "Текущий этап, коэффициент и следующий шаг", href: "/my-stage", icon: "stage", keywords: ["мой прогресс", "этап", "коэффициент", "риск", "заработано"] },
  { id: "my-practice", label: "Практика", description: "Мои задания и результаты проверок наставника", href: "/my-practice", icon: "history", keywords: ["моя практика", "задание", "проверка", "оценка", "наставник", "критерии"] },
  { id: "learning", label: "Обучение", description: "Курсы, уроки и тесты по этапам развития", href: "/learning", icon: "book", keywords: ["курс", "урок", "тест", "материал", "конспект"] },
];

const catalogByRole = Object.freeze({
  [DemoRole.EMPLOYEE]: [
    ...employeePersonalEntries,
    ...courseEntries,
    ...materialEntries,
    profileEntry,
  ],
  [DemoRole.MASTER]: [
    { id: "reviews", label: "Проверка работ", description: "Практические работы сотрудников", href: "/reviews", icon: "check", keywords: ["задания на проверку", "проверка", "оценка", "критерии", "практика", "фото"] },
    { id: "team", label: "Команда", description: "Сотрудники и их прогресс", href: "/team", icon: "users", keywords: ["моя команда", "сотрудники", "филиал", "команда", "прогресс"] },
    { id: "practice-requests-master", label: "Запросы на практику", description: "Создание и обработка запросов", href: "/practice-requests", icon: "clock", keywords: ["запросы практики", "запрос", "практика", "капот", "автомобиль", "объект"] },
    { id: "learning", label: "Обучение", description: "Курсы и материалы команды", href: "/learning", icon: "book", keywords: ["база обучения", "курс", "урок", "материал"] },
    ...courseEntries,
    ...materialEntries,
    profileEntry,
  ],
  [DemoRole.HR]: hrCatalogEntries,
  [DemoRole.CURATOR]: [
    ...employeePersonalEntries,
    { id: "curator-students", label: "Мои студенты", description: "Поток, этапы и задания практикума", href: "/curator", icon: "users", keywords: ["студенты", "предварительная программа", "практикум", "проверка"] },
    ...courseEntries,
    ...materialEntries,
    profileEntry,
  ],
  [DemoRole.ADMIN]: [
    { id: "admin-dashboard", label: "Администрирование", description: "Обзор платформы и счётчики", href: "/admin", icon: "shield", keywords: ["админ", "обзор", "дашборд"] },
    { id: "admin-analytics", label: "Аналитика", description: "KPI и графики платформы", href: "/admin/analytics", icon: "chart", keywords: ["аналитика", "графики", "метрики", "kpi"] },
    { id: "admin-users", label: "Пользователи", description: "Учётные записи и роли", href: "/admin/users", icon: "users", keywords: ["пользователи", "учётки", "роли", "блокировка"] },
    { id: "admin-tests", label: "Тесты", description: "Учебные тесты и ключи ответов", href: "/admin/tests", icon: "check", keywords: ["тесты", "вопросы", "проверка знаний"] },
    { id: "admin-news", label: "Новости", description: "Лента объявлений", href: "/admin/news", icon: "spark", keywords: ["новости", "объявления", "лента"] },
    { id: "admin-catalog", label: "Материалы", description: "Создание и редактирование учебных материалов", href: "/admin/catalog", icon: "book", keywords: ["материалы", "каталог", "черновик", "публикация"] },
    { id: "admin-ai-mentor", label: "AI-наставник", description: "Модели, индекс, транскрибация и проверки качества", href: "/admin/ai-mentor", icon: "spark", keywords: ["ai", "ии", "rag", "gemini", "voyage", "транскрибация", "индекс", "диагностика"] },
    { id: "admin-settings", label: "Настройки", description: "Филиалы, наставники и feature flags", href: "/admin/settings", icon: "profile", keywords: ["настройки", "филиалы", "tenant"] },
    ...hrCatalogEntries,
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
