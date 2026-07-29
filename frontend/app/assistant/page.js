import { AIMentorClient } from "@/components/AIMentorClient";
import { Icon } from "@/components/Icons";

export const metadata = {
  title: "AI-наставник — развитие оклейщика",
};

export default function AssistantPage() {
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">База знаний</span>
          <h1>AI-наставник</h1>
          <p>Отвечает только по учебным материалам платформы и всегда указывает источник. Если уверенного ответа нет — честно скажет и предложит обратиться к наставнику.</p>
        </div>
      </header>
      <section className="learning-notice" role="note">
        <Icon name="alert" size={20} />
        <div>
          <strong>Это не замена наставнику</strong>
          <span>AI не оценивает работу, не советует по кадровым вопросам и не называет зарплату или коэффициент — с этим только к HR и наставнику.</span>
        </div>
      </section>
      <AIMentorClient />
    </main>
  );
}
