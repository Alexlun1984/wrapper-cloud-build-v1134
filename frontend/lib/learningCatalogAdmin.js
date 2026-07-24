import { learningCourses } from "./learningContent.js";
import { learningMaterials } from "./learningMaterials.js";

export function createDefaultLearningCatalog() {
  const timestamp = "2026-07-24T00:00:00Z";
  const courses = learningCourses.map((course, index) => ({
    id: course.id, slug: course.slug, title: course.title, summary: course.summary,
    position: index + 1, status: "active", version: 1, createdAt: timestamp, updatedAt: timestamp,
  }));
  const positions = new Map();
  const lessons = learningMaterials.map((material) => {
    const position = (positions.get(material.courseId) ?? 0) + 1;
    positions.set(material.courseId, position);
    return {
      id: `LESSON-${material.id}`, courseId: material.courseId, title: material.title,
      position, materialId: material.id, required: true, status: "active", version: 1,
      createdAt: timestamp, updatedAt: timestamp,
    };
  });
  return { courses, lessons };
}
