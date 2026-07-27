import { CatalogPublishClient } from "@/components/CatalogPublishClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AdminCatalogPage() {
  const [materials, courses] = await Promise.all([
    developmentRepository.getLearningMaterials({ includeArchived: false }),
    developmentRepository.getLearningCourses(),
  ]);
  return <CatalogPublishClient initialMaterials={materials.data.items} initialCourses={courses.data.items} />;
}
