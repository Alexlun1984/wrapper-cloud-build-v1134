import { CuratorWorkspaceClient } from "@/components/CuratorWorkspaceClient";

export default function CuratorPage() {
  return (
    <main className="page curator-page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Предварительная программа</span>
          <h1>Мои студенты</h1>
          <p>Поток практикума: назначайте задания и проверяйте доказательства выполнения.</p>
        </div>
      </header>
      <CuratorWorkspaceClient />
    </main>
  );
}
