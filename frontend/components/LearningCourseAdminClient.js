"use client";

import { useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";

export function LearningCourseAdminClient({ initialCourses, initialLessons, materials }) {
  const [courses, setCourses] = useState(initialCourses);
  const [lessons, setLessons] = useState(initialLessons);
  const [selected, setSelected] = useState(initialCourses[0]?.id ?? "");
  const [reason, setReason] = useState("Актуализация учебной программы");
  const [state, setState] = useState({ pending: "", message: "", error: "" });
  const activeMaterials = useMemo(() => materials.filter((item) => item.status === "active"), [materials]);
  const courseLessons = lessons.filter((item) => item.courseId === selected).sort((a,b)=>a.position-b.position);
  const selectedCourse = courses.find((item) => item.id === selected);

  async function reload() {
    const [courseResponse, lessonResponse] = await Promise.all([
      developmentRepository.getLearningCourses(), developmentRepository.getLearningLessons(),
    ]);
    setCourses(courseResponse.data.items); setLessons(lessonResponse.data.items);
  }
  async function saveCourse(course) {
    setState({ pending: course.id, message: "", error: "" });
    try {
      await developmentRepository.updateLearningCourse(course.id, {
        title: course.title, summary: course.summary, position: Number(course.position),
        reason, expectedVersion: course.version,
      });
      await reload(); setState({ pending: "", message: "Курс сохранён.", error: "" });
    } catch (error) { setState({ pending: "", message: "", error: toErrorMessage(error) }); }
  }
  async function saveLesson(lesson) {
    setState({ pending: lesson.id, message: "", error: "" });
    try {
      await developmentRepository.updateLearningLesson(lesson.id, {
        title: lesson.title, position: Number(lesson.position), materialId: lesson.materialId,
        required: lesson.required, reason, expectedVersion: lesson.version,
      });
      await reload(); setState({ pending: "", message: "Урок сохранён и связан с материалом.", error: "" });
    } catch (error) { setState({ pending: "", message: "", error: toErrorMessage(error) }); }
  }
  const updateCourse = (id, patch) => setCourses((items)=>items.map((item)=>item.id===id?{...item,...patch}:item));
  const updateLesson = (id, patch) => setLessons((items)=>items.map((item)=>item.id===id?{...item,...patch}:item));
  return (
    <div className="learning-admin-grid">
      <section className="panel">
        <div className="section-heading"><div><span className="eyebrow">Состав курса · {selectedCourse?.title ?? "не выбран"}</span><h2>Уроки и материалы</h2></div></div>
        <label className="stage-form-wide">Причина изменения<textarea rows="2" value={reason} onChange={(e)=>setReason(e.target.value)} placeholder="Кратко объясните, что изменилось" /></label>
        {state.message && <div className="success-banner">{state.message}</div>}
        {state.error && <div className="error-banner">{state.error}</div>}
        <div className="learning-admin-list learning-admin-list-lessons">
          {courseLessons.map((lesson)=>(
            <article className="learning-admin-card" key={lesson.id}>
              <label>Название<input value={lesson.title} onChange={(e)=>updateLesson(lesson.id,{title:e.target.value})}/></label>
              <div className="lesson-admin-row">
                <label className="lesson-admin-order">Порядок<input type="number" min="1" value={lesson.position} onChange={(e)=>updateLesson(lesson.id,{position:e.target.value})}/></label>
                <label className="lesson-admin-material">Материал<select title={activeMaterials.find((material)=>material.id===lesson.materialId)?.title ?? ""} value={lesson.materialId} onChange={(e)=>updateLesson(lesson.id,{materialId:e.target.value})}>{activeMaterials.map((material)=><option key={material.id} value={material.id}>{material.title}</option>)}</select></label>
              </div>
              <label className="checkbox-row"><input type="checkbox" checked={lesson.required} onChange={(e)=>updateLesson(lesson.id,{required:e.target.checked})}/> Обязательный урок</label>
              <button type="button" className="button button-primary" disabled={state.pending===lesson.id} onClick={()=>saveLesson(lesson)}>Сохранить урок</button>
            </article>
          ))}
        </div>
      </section>
      <section className="panel">
        <div className="section-heading"><div><span className="eyebrow">Порядок программы</span><h2>Курсы</h2></div></div>
        <div className="learning-admin-list learning-admin-list-courses">
          {courses.sort((a,b)=>a.position-b.position).map((course)=>(
            <article className={`learning-admin-card ${selected===course.id?"is-selected":""}`} key={course.id}>
              <button type="button" className="learning-admin-select" onClick={()=>setSelected(course.id)}>{course.title}</button>
              <label>Название<input value={course.title} onChange={(e)=>updateCourse(course.id,{title:e.target.value})}/></label>
              <label>Описание<textarea rows="2" value={course.summary} onChange={(e)=>updateCourse(course.id,{summary:e.target.value})}/></label>
              <label>Порядок<input type="number" min="1" value={course.position} onChange={(e)=>updateCourse(course.id,{position:e.target.value})}/></label>
              <button type="button" className="button button-secondary" disabled={state.pending===course.id} onClick={()=>saveCourse(course)}>Сохранить курс</button>
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}
