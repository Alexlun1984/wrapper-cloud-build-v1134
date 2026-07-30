// Приложение 1: дорожная карта оклейщика, утверждена заказчиком 2026-07-30.
// Уровень ЗП виден только HR/администратору (см. app/hr/coefficients/page.js);
// на публичную страницу /learning уровни ЗП не выводятся.
export const coefficientRoadmapSource = "customer-appendix-1-2026-07-30";

export const coefficientRoadmap = [
  {
    coefficient: 0,
    label: "Обучение",
    salaryGroups: [
      {
        salaryWithoutBonus: "от 150 до 300 руб.",
        items: [{ name: "К2.1", deadline: "7 дней (до момента трудоустройства)" }],
      },
    ],
    salaryWithBonus: "—",
    normalDuration: "5 дней",
  },
  {
    coefficient: 1,
    label: "Базовый уровень",
    salaryGroups: [
      {
        salaryWithoutBonus: "от 1200 до 3000 руб.",
        items: [{ name: "К3.1", deadline: "от 1 до 3 мес." }],
      },
      {
        salaryWithoutBonus: "от 2500 до 3400 руб.",
        items: [{ name: "Передние крылья целиком", deadline: "от 1 до 6 мес." }],
      },
    ],
    salaryWithBonus: "до 5000+ руб.",
    normalDuration: "2,5 мес.",
  },
  {
    coefficient: 1.05,
    label: "Начальный уровень",
    salaryGroups: [
      {
        salaryWithoutBonus: "от 3000 до 4200 руб.",
        items: [
          { name: "Зеркала", deadline: "от 2 до 10 мес." },
          { name: "Бампер", deadline: "от 2 до 13 мес." },
          { name: "К6", deadline: "от 2 до 14 мес." },
        ],
      },
    ],
    salaryWithBonus: "до 6000+ руб.",
    normalDuration: "4,5 мес.",
  },
  {
    coefficient: 1.1,
    label: "Начальный уровень",
    salaryGroups: [
      {
        salaryWithoutBonus: "от 3200 до 4500 руб.",
        items: [
          { name: "Сложные зеркала", deadline: "от 3 до 18 мес." },
          { name: "Сложные бампера", deadline: "от 3 до 18 мес." },
        ],
      },
      {
        salaryWithoutBonus: "от 3500 до 4700 руб.",
        items: [
          { name: "Двери целиком", deadline: "от 4 до 18 мес." },
          { name: "Задние крылья целиком", deadline: "от 4 до 18 мес." },
        ],
      },
      {
        salaryWithoutBonus: "от 4000 до 5500 руб.",
        items: [
          { name: "К6", deadline: "от 6 до 20 мес." },
          { name: "Авто целиком", deadline: "от 8 до 20 мес." },
        ],
      },
    ],
    salaryWithBonus: "до 7000+ руб.",
    normalDuration: "9 мес.",
  },
  {
    coefficient: 1.15,
    label: "Мастер оклейки",
    salaryGroups: [
      {
        salaryWithoutBonus: "от 5800 до 8000 руб.",
        items: [
          { name: "Сложные авто целиком", deadline: "от 10 до 24 мес." },
          { name: "Работа в команде", deadline: "от 10 до 24 мес." },
        ],
      },
    ],
    salaryWithBonus: "до 8500+ руб.",
    normalDuration: "18 мес.",
  },
  {
    coefficient: 1.2,
    label: "Гуру оклейки",
    salaryGroups: [
      {
        salaryWithoutBonus: "от 6500 до 9000 руб.",
        items: [
          { name: "Любые работы по оклейке", deadline: "от 14 до 36 мес." },
          { name: "Обучение, мастер-классы", deadline: "от 14 до 36 мес." },
        ],
      },
    ],
    salaryWithBonus: "до 11000+ руб.",
    normalDuration: "16 мес.",
  },
];

export const coefficientRoadmapNote =
  "Под доплатами понимается доплата за работу в вечернее/ночное время, выходные дни, индивидуальные премии.";
