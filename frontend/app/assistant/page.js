import { AIMentorClient } from "@/components/AIMentorClient";
import { Icon } from "@/components/Icons";

export const metadata = {
  title: "AI-наставник — развитие оклейщика",
};

export default function AssistantPage() {
  return (
    <main className="page assistant-page">
      <header className="assistant-hero">
        <div className="assistant-hero-icon" aria-hidden="true">
          <Icon name="spark" size={28} />
        </div>
        <div className="assistant-hero-copy">
          <span className="eyebrow">База знаний VinylStudio</span>
          <h1>AI-наставник</h1>
          <p>Поможет быстро найти ответ в учебных материалах и покажет, на какие источники опирался.</p>
        </div>
        <div className="assistant-status">
          <span className="assistant-status-dot" />
          На связи
        </div>
      </header>
      <section className="assistant-notice" role="note">
        <Icon name="alert" size={20} />
        <div>
          <strong>Отвечает только по базе знаний</strong>
          <span>Не оценивает работу и не консультирует по кадровым вопросам, зарплате или коэффициентам — с этим лучше обратиться к HR или наставнику.</span>
        </div>
      </section>
      <AIMentorClient />
    </main>
  );
}
