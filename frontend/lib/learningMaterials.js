import { learningContentVersion, learningCourses } from "./learningContent.js";
import { wrappingLearningMaterials } from "./wrappingLearningMaterials.js";

const sourcePrefixes = {
  "COURSE-ORG": "02-work-organization",
  "COURSE-PROBATION": "08-probation",
  "COURSE-TOOLS": "03-tools",
  "COURSE-SAFETY": "04-safety",
  "COURSE-QUALITY": "05-quality-standards",
  "COURSE-QUALIFICATION": "07-qualification",
};

const legacyLearningMaterials = learningCourses.flatMap((course) =>
  course.sections.slice(0, 3).map((section, index) => {
    const number = String(index + 1).padStart(2, "0");
    const sourceNumber = String(index + 1).padStart(3, "0");
    return {
      id: `${course.id}-MAT-${number}`,
      slug: `${course.slug}-${number}`,
      courseId: course.id,
      courseSlug: course.slug,
      courseTitle: course.title,
      category: course.category,
      title: section.title,
      summary: section.items[0],
      materialType: "text",
      required: true,
      position: index + 1,
      estimatedMinutes: Math.max(5, section.items.length * 3),
      tags: course.tags,
      content: section.items,
      productRules: course.productRules,
      sourceMaterialKey: `${sourcePrefixes[course.id]}:${sourceNumber}`,
      sourceVersion: learningContentVersion,
      reviewStatus: "reviewed",
      status: "active",
      version: 1,
      createdAt: "2026-07-24T00:00:00Z",
      updatedAt: "2026-07-24T00:00:00Z",
      sourceId: course.sourceId,
    };
  }),
);

void legacyLearningMaterials;
export const learningMaterials = wrappingLearningMaterials;

export function getLearningMaterial(id) {
  return learningMaterials.find((material) => material.id === id) ?? null;
}

export function getLearningMaterialBySourceKey(sourceMaterialKey) {
  return learningMaterials.find((material) => material.sourceMaterialKey === sourceMaterialKey) ?? null;
}

export function learningMaterialHref(material) {
  return `/learning/materials/${encodeURIComponent(material.id)}`;
}
