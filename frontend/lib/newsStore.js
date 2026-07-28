"use client";

import { useSyncExternalStore } from "react";

let news = [
  { id: "NEWS-SEED-1", date: "24.07.2026", important: true, text: "Обновлён стандарт качества оклейки — добавлены примеры дефектов 4 и 5 категории." },
  { id: "NEWS-SEED-2", date: "21.07.2026", important: false, text: "В каталог этапов добавлено «Развитие наставничества» для коэффициента 1,15+." },
  { id: "NEWS-SEED-3", date: "16.07.2026", important: true, text: "Напоминание: аптечка и средства первой помощи проверяются наставником еженедельно." },
  { id: "NEWS-SEED-4", date: "09.07.2026", important: false, text: "Опубликован курс по базе знаний оклейки тонировочной плёнкой." },
  { id: "NEWS-SEED-5", date: "02.07.2026", important: false, text: "Обновлена памятка по приёмке автомобиля клиента перед началом работ." },
  { id: "NEWS-SEED-6", date: "25.06.2026", important: false, text: "Филиал №2 перешёл на новый график проверки практических заданий." },
];
const listeners = new Set();

function emit() {
  listeners.forEach((listener) => listener());
}

function subscribe(listener) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function getSnapshot() {
  return news;
}

export function addNews({ text, important = false }) {
  const entry = {
    id: `NEWS-${Date.now()}`,
    date: new Date().toLocaleDateString("ru-RU"),
    important: Boolean(important),
    text: String(text).trim(),
  };
  news = [entry, ...news];
  emit();
  return entry;
}

export function useNews() {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}
