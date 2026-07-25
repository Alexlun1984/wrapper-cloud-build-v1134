import { learningContentVersion, learningCourses } from "./learningContent.js";
import { unicraftMaterials } from "./unicraftCatalog.js";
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

const unicraftTypeMap = {
  video: "video_summary",
  pdf: "ocr_document",
  practice: "checklist",
  text: "text",
  material: "text",
};

const synchronizedUnicraftMaterials = unicraftMaterials.map((material) => ({
  id: `UNICRAFT-${material.id.toUpperCase()}`,
  slug: `${material.courseSlug}-${material.id}`,
  courseId: material.courseId,
  courseSlug: material.courseSlug,
  courseTitle: material.courseTitle,
  category: material.category,
  title: material.title,
  summary: `Материал №${material.position} из курса «${material.courseTitle}».`,
  materialType: unicraftTypeMap[material.kind] ?? "text",
  required: true,
  position: material.position,
  estimatedMinutes: 5,
  tags: ["Unicraft", material.kind],
  content: [
    "Карточка и порядок материала синхронизированы с актуальным каталогом Unicraft.",
    `Источник: ${material.sourceUrl}`,
  ],
  sourceMaterialKey: `unicraft:${material.sourceCourseId}:${material.id}`,
  sourceVersion: learningContentVersion,
  reviewStatus: "draft",
  status: "active",
  version: 1,
  createdAt: "2026-07-25T00:00:00Z",
  updatedAt: "2026-07-25T00:00:00Z",
  sourceId: material.id,
  sourceUrl: material.sourceUrl,
}));

export const learningMaterials = [
  ...synchronizedUnicraftMaterials,
  ...wrappingLearningMaterials,
];

export function getLearningMaterial(id) {
  return learningMaterials.find((material) => material.id === id) ?? null;
}

export function getLearningMaterialBySourceKey(sourceMaterialKey) {
  return learningMaterials.find((material) => material.sourceMaterialKey === sourceMaterialKey) ?? null;
}

export function learningMaterialHref(material) {
  return `/learning/materials/${encodeURIComponent(material.id)}`;
}
