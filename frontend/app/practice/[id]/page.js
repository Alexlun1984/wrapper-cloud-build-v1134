import Link from "next/link";
import { notFound } from "next/navigation";
import { Icon } from "@/components/Icons";
import { PracticeReviewClient } from "@/components/PracticeReviewClient";
import { practicalTasks, getPracticalTask } from "@/lib/fixtures";

export function generateStaticParams() {
  return Object.keys(practicalTasks).map((id) => ({ id }));
}

export default async function PracticePage({ params }) {
  const { id } = await params;
  const task = getPracticalTask(id);
  if (!task) notFound();

  return (
    <main className="page">
      <div className="breadcrumb"><Link href={`/hr/${task.employeeId}`}>{task.employeeName}</Link><Icon name="chevron" size={14} /><span>{task.id}</span></div>
      <header className="page-header practice-header">
        <div><span className="eyebrow">{task.id} · попытка {task.attempt}</span><h1>{task.kit}: {task.title}</h1><p>{task.employeeName} · версия критериев {task.criteriaVersion}</p></div>
        <span className="status-pill status-onTrack"><span className="status-dot" />{task.status}</span>
      </header>
      <PracticeReviewClient task={task} />
    </main>
  );
}
