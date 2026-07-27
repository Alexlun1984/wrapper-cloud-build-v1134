import Link from "next/link";
import { notFound } from "next/navigation";
import { UserCardClient } from "@/components/UserCardClient";
import { Icon } from "@/components/Icons";
import { ErrorCode, RepositoryError } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AdminUserCardPage({ params }) {
  const { id } = await params;
  let user;
  try {
    const response = await developmentRepository.getUser(id);
    user = response.data;
  } catch (error) {
    if (error instanceof RepositoryError && error.code === ErrorCode.NOT_FOUND) notFound();
    throw error;
  }

  let linkedEmployee = null;
  if (user.linkedEmployeeId) {
    try {
      const employeeResponse = await developmentRepository.getEmployee(user.linkedEmployeeId);
      linkedEmployee = employeeResponse.data;
    } catch (error) {
      if (!(error instanceof RepositoryError && error.code === ErrorCode.NOT_FOUND)) {
        throw error;
      }
    }
  }

  return (
    <main className="page">
      <div className="breadcrumb">
        <Link href="/admin/users">Пользователи</Link>
        <Icon name="chevron" size={14} />
        <span>{user.displayName}</span>
      </div>
      <UserCardClient initialUser={user} linkedEmployee={linkedEmployee} />
    </main>
  );
}
