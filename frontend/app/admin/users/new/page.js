import Link from "next/link";
import { UserCreateClient } from "@/components/UserCreateClient";
import { Icon } from "@/components/Icons";

export const dynamic = "force-dynamic";

export default function AdminUserCreatePage() {
  return (
    <main className="page narrow-page">
      <div className="breadcrumb">
        <Link href="/admin/users">Пользователи</Link>
        <Icon name="chevron" size={14} />
        <span>Новая учётка</span>
      </div>
      <header className="page-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Создать учётную запись</h1>
          <p>Укажите ID, email, роль и основание. Для сотрудника и наставника нужна связь с карточкой.</p>
        </div>
      </header>
      <UserCreateClient />
    </main>
  );
}
