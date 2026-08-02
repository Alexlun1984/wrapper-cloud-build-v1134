import { MentorEmployeeDetailClient } from "@/components/MentorEmployeeDetailClient";

export default async function MentorEmployeePage({ params }) {
  const { id } = await params;
  return <MentorEmployeeDetailClient employeeId={id} />;
}
