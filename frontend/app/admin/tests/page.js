import { LearningTestsAdminGate } from "@/components/LearningTestsAdminGate";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function LearningTestsAdminPage() {
  const [testsResponse, coursesResponse] = await Promise.all([
    developmentRepository.getLearningTests(),
    developmentRepository.getLearningCourses(),
  ]);
  return (
    <LearningTestsAdminGate
      initialTests={testsResponse.data.items}
      courses={coursesResponse.data.items}
    />
  );
}
