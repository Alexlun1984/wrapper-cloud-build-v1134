import Link from "next/link";
import { UserListClient } from "@/components/UserListClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AdminUsersPage() {
  const response = await developmentRepository.getUsers();
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Пользователи</h1>
          <p>Учётные записи, роли и доступ. Откройте карточку, чтобы изменить данные или статус.</p>
        </div>
        <div className="page-header-actions">
          <Link className="button button-primary" href="/admin/users/new">Создать учётку</Link>
        </div>
      </header>
      <UserListClient initialUsers={response.data.items} />
    </main>
  );
}
