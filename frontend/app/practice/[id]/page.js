import Link from "next/link";
import { notFound } from "next/navigation";
import { Icon } from "@/components/Icons";
import { PracticeReviewClient } from "@/components/PracticeReviewClient";
import { PracticeSubmissionClient } from "@/components/PracticeSubmissionClient";
import { ErrorCode, RepositoryError } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { PracticeStatus } from "@/lib/api/statuses";

export const dynamic = "force-dynamic";

export function generateStaticParams() {
  return developmentRepository.listPracticalTaskIds().map((id) => ({ id }));
}

export default async function PracticePage({ params }) {
  const { id } = await params;
  let task;
  try {
    task = (await developmentRepository.getPracticalTask(id)).data;
  } catch (error) {
    if (error instanceof RepositoryError && error.code === ErrorCode.NOT_FOUND) notFound();
    throw error;
  }

  return (
    <main className="page">
      <div className="breadcrumb"><Link href={`/hr/${task.employee.id}`}>{task.employee.displayName}</Link><Icon name="chevron" size={14} /><span>{task.id}</span></div>
      <header className="page-header practice-header">
        <div><span className="eyebrow">{task.id} · попытка {task.attemptNumber}</span><h1>{task.kitCode}: {task.title}</h1><p>{task.employee.displayName} · версия критериев {task.criteriaVersion}</p></div>
        <span className="status-pill status-onTrack"><span className="status-dot" />{task.statusLabel}</span>
      </header>
      {[PracticeStatus.ASSIGNED, PracticeStatus.IN_PROGRESS].includes(task.status)
        ? <PracticeSubmissionClient task={task} />
        : <PracticeReviewClient task={task} />}
    </main>
  );
}
