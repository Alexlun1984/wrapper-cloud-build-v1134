import { Icon } from "./Icons";

const newsItems = [
  { date: "24.07.2026", important: true, text: "Обновлён стандарт качества оклейки — добавлены примеры дефектов 4 и 5 категории." },
  { date: "21.07.2026", important: false, text: "В каталог этапов добавлено «Развитие наставничества» для коэффициента 1,15+." },
  { date: "16.07.2026", important: true, text: "Напоминание: аптечка и средства первой помощи проверяются мастером еженедельно." },
  { date: "09.07.2026", important: false, text: "Опубликован курс по базе знаний оклейки тонировочной плёнкой." },
  { date: "02.07.2026", important: false, text: "Обновлена памятка по приёмке автомобиля клиента перед началом работ." },
  { date: "25.06.2026", important: false, text: "Филиал №2 перешёл на новый график проверки практических заданий." },
];

export function NewsFeed() {
  return (
    <aside className="news-rail" aria-label="Новости студии">
      <div className="news-rail-heading">
        <span className="eyebrow">Компания</span>
        <h2><Icon name="bell" size={18} /> Новости</h2>
      </div>
      <ul className="news-list">
        {newsItems.map((item) => (
          <li key={item.date + item.text} className="news-item">
            <div className="news-item-meta">
              <span className="news-date">{item.date}</span>
              {item.important && <span className="news-flag">Важно</span>}
            </div>
            <p>{item.text}</p>
          </li>
        ))}
      </ul>
    </aside>
  );
}
