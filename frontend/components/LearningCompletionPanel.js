"use client";

import { useEffect, useState } from "react";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { getLearningMaterialBySourceKey, learningMaterialHref } from "@/lib/learningMaterials";
import Link from "next/link";

export function LearningCompletionPanel({ courseSlug }) {
  const { user } = useAuth();
  const [progress, setProgress] = useState(null);
  const [state, setState] = useState({ pending: "", error: "", message: "" });
  useEffect(() => {
    let active = true;
    if (user?.role !== "employee") return undefined;
    developmentRepository.getMyLearningProgress(user.id)
      .then((response)=>{ if(active)setProgress(response.data); })
      .catch((error)=>{ if(active)setState({pending:"",error:toErrorMessage(error),message:""}); });
    return ()=>{active=false;};
  }, [user]);
  if (user?.role !== "employee") return null;
  const course = progress?.courses.find((item)=>item.slug===courseSlug);
  if (!progress) return <section className="panel completion-panel"><span className="state-spinner"/> Загружаем прогресс…</section>;
  if (!course) return <section className="panel completion-panel"><p>Этот курс пока не назначен вам в учебную траекторию.</p></section>;
  async function complete(lessonId) {
    setState({pending:lessonId,error:"",message:""});
    try {
      const response = await developmentRepository.completeLearningLesson(user.id,{lessonId,expectedVersion:progress.version});
      setProgress(response.data.progress); setState({pending:"",error:"",message:"Урок отмечен пройденным."});
    } catch(error){setState({pending:"",error:toErrorMessage(error),message:""});}
  }
  return (
    <section className="panel completion-panel">
      <div className="section-heading"><div><span className="eyebrow">Мой прогресс</span><h2>Уроки курса</h2></div><strong>{course.completedLessons}/{course.totalLessons}</strong></div>
      {state.message&&<div className="success-banner">{state.message}</div>}{state.error&&<div className="error-banner">{state.error}</div>}
      <div className="completion-list">
        {course.lessons.map((lesson)=>(
          <div className="completion-row" id={`lesson-${lesson.id}`} key={lesson.id}>
            <div>{getLearningMaterialBySourceKey(lesson.sourceMaterialKey) ? <Link href={learningMaterialHref(getLearningMaterialBySourceKey(lesson.sourceMaterialKey))}><strong>{lesson.title}</strong></Link> : <strong>{lesson.title}</strong>}<span>{lesson.status==="completed"?"Пройден":"Не пройден"}</span></div>
            {lesson.status==="completed"?<span className="status-badge"><Icon name="check" size={14}/> Готово</span>:<button className="button button-primary" type="button" disabled={state.pending===lesson.id} onClick={()=>complete(lesson.id)}>Отметить пройденным</button>}
          </div>
        ))}
      </div>
      <small>Эта отметка показывает ваш прогресс в курсе.</small>
    </section>
  );
}
