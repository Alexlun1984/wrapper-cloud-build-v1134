import { learningContentVersion, learningCourses } from "./learningContent.js";

const definitions = [
  ["WRAP-SAFE-01","ppe-and-safe-work","COURSE-SAFETY","СИЗ и безопасное рабочее место","Подготовка поста, СИЗ и проверка инструмента до начала оклейки.","safety_instruction",10],
  ["WRAP-SAFE-02","heat-gun-and-knife","COURSE-SAFETY","Фен и нож без повреждения автомобиля","Правила нагрева, реза и защиты ЛКП.","safety_instruction",12],
  ["WRAP-PREP-01","vehicle-acceptance","COURSE-ORG","Приёмка и фотофиксация","Осмотр автомобиля и фиксация исходных дефектов.","checklist",10],
  ["WRAP-PREP-02","wash-and-cleaning","COURSE-ORG","Мойка и глубокая очистка","Удаление грязи, битума и загрязнений из кромок.","text",15],
  ["WRAP-PREP-03","disassembly-and-masking","COURSE-TOOLS","Разборка, защита и маскировка","Безопасное снятие элементов и защита соседних зон.","checklist",18],
  ["WRAP-PREP-04","surface-degreasing","COURSE-TOOLS","Обезжиривание поверхности","Финальная подготовка поверхности перед аппликацией.","text",10],
  ["WRAP-APP-01","film-properties-and-cutting","COURSE-PROBATION","Свойства плёнки и раскрой","Ориентация материала, припуски и экономичный раскрой.","text",15],
  ["WRAP-APP-02","flat-panel-application","COURSE-PROBATION","Оклейка плоской детали","Базовая техника фиксации, натяжения и выгонки воздуха.","text",20],
  ["WRAP-APP-03","edges-recesses-postheat","COURSE-QUALITY","Кромки, углубления и постнагрев","Формирование сложных зон и стабилизация материала.","quality_standard",18],
  ["WRAP-APP-04","hood-wrapping","COURSE-QUALITY","Оклейка капота","Последовательность укладки большого полотна.","text",22],
  ["WRAP-CPLX-01","door-fender-wrapping","COURSE-QUALIFICATION","Дверь и крыло","Работа с ручками, рёбрами, торцами и сопряжениями.","text",24],
  ["WRAP-CPLX-02","mirror-and-complex-geometry","COURSE-QUALIFICATION","Зеркало и сложная геометрия","Выбор цельной аппликации или технологического шва.","text",25],
  ["WRAP-QC-01","quality-inspection","COURSE-QUALITY","Финальный контроль оклейки","Осмотр результата, фиксация дефектов и решение о переделке.","quality_standard",15],
  ["WRAP-QC-02","care-and-handover","COURSE-QUALITY","Уход и выдача автомобиля","Правила выдержки, ухода и передачи результата заказчику.","checklist",10],
];

export const wrappingLearningMaterials = definitions.map(([id,slug,courseId,title,summary,materialType,estimatedMinutes],index)=>{
  const course = learningCourses.find((item)=>item.id===courseId);
  return {
    id, slug, courseId, courseSlug:course.slug, courseTitle:course.title, category:course.category,
    title, summary, materialType, required:true, position:index+1, estimatedMinutes,
    tags:["оклейка", course.category], content:[summary], productRules:course.productRules,
    sourceMaterialKey:`wrapping-core:${slug}`, sourceVersion:learningContentVersion,
    reviewStatus:"reviewed", status:"active", version:1,
    createdAt:"2026-07-24T00:00:00Z", updatedAt:"2026-07-24T00:00:00Z", sourceId:course.sourceId,
  };
});
