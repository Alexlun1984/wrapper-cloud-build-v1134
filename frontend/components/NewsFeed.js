import { Icon } from "./Icons";
import { useNews } from "@/lib/newsStore";

export function NewsFeed() {
  const newsItems = useNews();
  return (
    <aside className="news-rail" aria-label="Новости студии">
      <div className="news-rail-heading">
        <span className="eyebrow">Компания</span>
        <h2><Icon name="bell" size={18} /> Новости</h2>
      </div>
      <ul className="news-list">
        {newsItems.map((item) => (
          <li key={item.id} className="news-item">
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
