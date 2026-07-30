import { MyReviewsClient } from "@/components/MyReviewsClient";

export const dynamic = "force-dynamic";

export default function ReviewsPage() {
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Практика команды</span><h1>Задания на проверку</h1><p>Сначала откройте работы, которые ждут вашего решения.</p></div>
      </header>
      <MyReviewsClient />
    </main>
  );
}
