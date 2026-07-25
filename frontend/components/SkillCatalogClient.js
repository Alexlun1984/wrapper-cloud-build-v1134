"use client";

import { useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { Icon } from "./Icons";

const categoryLabels = Object.freeze({
  safety: "Безопасность",
  preparation: "Подготовка",
  application: "Оклейка",
  finishing: "Завершение",
  quality: "Качество",
  soft: "Гибкие навыки",
  leadership: "Лидерство",
});

const levelLabels = Object.freeze({
  basic: "Базовый",
  intermediate: "Средний",
  advanced: "Продвинутый",
  expert: "Экспертный",
});

const evidenceLabels = Object.freeze({
  photo: "Фото",
  video: "Видео",
  checklist: "Чек-лист",
  practical_review: "Проверка практики",
  attestation: "Аттестация",
});

const confirmationLabels = Object.freeze({
  confirmed_in_qualification_source: "Подтверждён программой развития",
  confirmed_in_learning_source: "Подтверждён учебными материалами",
  requires_catalog_owner_review: "Нужно проверить",
});

const emptyCreate = {
  id: "", code: "", title: "", description: "", category: "application", level: "basic",
  criteriaText: "", evidenceTypes: ["practical_review"], validityDays: 0, position: 1, reason: "",
};

function lines(value) {
  return [...new Set(value.split("\n").map((item) => item.trim()).filter(Boolean))];
}

function countLabel(value, one, few, many) {
  const mod10 = value % 10;
  const mod100 = value % 100;
  const form = mod10 === 1 && mod100 !== 11 ? one : mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14) ? few : many;
  return `${value} ${form}`;
}

function EvidenceSelector({ value, onChange }) {
  function toggle(code) {
    onChange(value.includes(code) ? value.filter((item) => item !== code) : [...value, code]);
  }
  return (
    <fieldset className="skill-evidence-selector">
      <legend>Как подтвердить навык</legend>
      <div>
        {Object.entries(evidenceLabels).map(([code, label]) => (
          <label key={code}><input type="checkbox" checked={value.includes(code)} onChange={() => toggle(code)} /> {label}</label>
        ))}
      </div>
    </fieldset>
  );
}

export function SkillCatalogClient({ initialSkills, initialKits }) {
  const [skills, setSkills] = useState(initialSkills);
  const [includeArchived, setIncludeArchived] = useState(false);
  const [create, setCreate] = useState(emptyCreate);
  const [editingId, setEditingId] = useState("");
  const [edit, setEdit] = useState(null);
  const [archiveReason, setArchiveReason] = useState({});
  const [state, setState] = useState({ pending: "", message: "", error: "" });
  const skillById = useMemo(() => new Map(skills.map((skill) => [skill.id, skill])), [skills]);
  const linkedSkillIds = useMemo(() => new Set(initialKits.flatMap((kit) => kit.skillIds)), [initialKits]);

  async function reload(showArchived = includeArchived) {
    const response = await developmentRepository.getSkills({ includeArchived: showArchived });
    setSkills(response.data.items);
  }

  async function toggleArchived(event) {
    const checked = event.target.checked;
    setIncludeArchived(checked);
    setState({ pending: "reload", message: "", error: "" });
    try {
      await reload(checked);
      setState({ pending: "", message: "", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function createSkill(event) {
    event.preventDefault();
    setState({ pending: "create", message: "", error: "" });
    try {
      const generatedCode = `SKILL-${Date.now().toString().slice(-10)}`;
      await developmentRepository.createSkill({
        id: generatedCode, code: generatedCode,
        title: create.title.trim(), description: create.description.trim(),
        category: create.category, level: create.level, criteria: lines(create.criteriaText),
        evidenceTypes: create.evidenceTypes, validityDays: Number(create.validityDays),
        position: Number(create.position), reason: create.reason.trim(),
      });
      setCreate(emptyCreate);
      await reload();
      setState({ pending: "", message: "Навык добавлен.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  function beginEdit(skill) {
    setEditingId(skill.id);
    setEdit({
      title: skill.title, description: skill.description, category: skill.category, level: skill.level,
      criteriaText: skill.criteria.join("\n"), evidenceTypes: skill.evidenceTypes,
      validityDays: skill.validityDays, position: skill.position, status: skill.status,
      reason: "", expectedVersion: skill.version,
    });
    setState({ pending: "", message: "", error: "" });
  }

  async function saveEdit(event) {
    event.preventDefault();
    setState({ pending: editingId, message: "", error: "" });
    try {
      await developmentRepository.updateSkill(editingId, {
        title: edit.title.trim(), description: edit.description.trim(),
        category: edit.category, level: edit.level, criteria: lines(edit.criteriaText),
        evidenceTypes: edit.evidenceTypes, validityDays: Number(edit.validityDays),
        position: Number(edit.position), status: edit.status, reason: edit.reason.trim(),
        expectedVersion: edit.expectedVersion,
      });
      setEditingId("");
      setEdit(null);
      await reload();
      setState({ pending: "", message: "Изменения навыка сохранены.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function archive(skill) {
    setState({ pending: `archive-${skill.id}`, message: "", error: "" });
    try {
      await developmentRepository.archiveSkill(skill.id, {
        reason: String(archiveReason[skill.id] ?? "").trim(),
        expectedVersion: skill.version,
      });
      await reload();
      setState({ pending: "", message: "Навык перемещён в архив.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  return (
    <div className="skill-catalog-layout">
      <section className="panel kit-catalog">
        <div className="section-heading">
          <div><span className="eyebrow">Квалификационные комплекты</span><h2>Комплекты навыков</h2></div>
          <span className="muted-count">{countLabel(initialKits.length, "комплект", "комплекта", "комплектов")}</span>
        </div>
        <div className="kit-grid">
          {initialKits.map((kit) => (
            <article className="kit-card" key={kit.id}>
              <div className="kit-card-heading"><strong>{kit.code}</strong><span>{countLabel(kit.skillIds.length, "навык", "навыка", "навыков")}</span></div>
              <h3>{kit.title}</h3>
              <p>{kit.description}</p>
              <div className={`kit-confirmation ${kit.confirmationStatus === "requires_catalog_owner_review" ? "kit-review" : ""}`}>
                {confirmationLabels[kit.confirmationStatus]}
              </div>
              <ul>
                {kit.skillIds.map((skillId) => <li key={skillId}>{skillById.get(skillId)?.title ?? "Навык недоступен"}</li>)}
              </ul>
            </article>
          ))}
        </div>
      </section>

      <form className="panel stage-create-form" onSubmit={createSkill}>
        <div className="section-heading"><div><h2>Добавить навык</h2></div></div>
        <div className="stage-form-grid">
          <label className="stage-form-wide"><span>Название</span><input required maxLength="200" value={create.title} onChange={(event) => setCreate({ ...create, title: event.target.value })} /></label>
          <label><span>Категория</span><select value={create.category} onChange={(event) => setCreate({ ...create, category: event.target.value })}>{Object.entries(categoryLabels).map(([code, label]) => <option key={code} value={code}>{label}</option>)}</select></label>
          <label><span>Уровень</span><select value={create.level} onChange={(event) => setCreate({ ...create, level: event.target.value })}>{Object.entries(levelLabels).map(([code, label]) => <option key={code} value={code}>{label}</option>)}</select></label>
          <label><span>Порядок</span><input required type="number" min="1" max="1000" value={create.position} onChange={(event) => setCreate({ ...create, position: event.target.value })} /></label>
          <label><span>Срок подтверждения, дней</span><input required type="number" min="0" max="3650" value={create.validityDays} onChange={(event) => setCreate({ ...create, validityDays: event.target.value })} /><small>0 — без срока</small></label>
          <label className="stage-form-wide"><span>Краткое описание</span><textarea rows="2" maxLength="2000" value={create.description} onChange={(event) => setCreate({ ...create, description: event.target.value })} /></label>
          <label className="stage-form-wide"><span>Критерии</span><textarea required rows="4" value={create.criteriaText} onChange={(event) => setCreate({ ...create, criteriaText: event.target.value })} placeholder="Каждый критерий с новой строки" /></label>
          <EvidenceSelector value={create.evidenceTypes} onChange={(evidenceTypes) => setCreate({ ...create, evidenceTypes })} />
          <label className="stage-form-wide"><span>Причина создания</span><textarea required minLength="10" rows="2" value={create.reason} onChange={(event) => setCreate({ ...create, reason: event.target.value })} placeholder="Кратко объясните решение" /></label>
        </div>
        <button className="button button-primary" type="submit" disabled={state.pending === "create"}>{state.pending === "create" ? "Добавляем…" : "Добавить навык"}</button>
      </form>

      <section className="panel stage-catalog">
        <div className="section-heading">
          <div><h2>Все навыки</h2></div>
          <label className="stage-archive-toggle"><input type="checkbox" checked={includeArchived} onChange={toggleArchived} /> Показать архивные</label>
        </div>
        <div className="stage-catalog-list">
          {skills.map((skill) => (
            <article className={`stage-catalog-item ${skill.status === "archived" ? "stage-catalog-archived" : ""}`} key={skill.id}>
              {editingId === skill.id ? (
                <form className="stage-edit-form" onSubmit={saveEdit}>
                  <div className="stage-form-grid">
                    <label className="stage-form-wide"><span>Название</span><input required value={edit.title} onChange={(event) => setEdit({ ...edit, title: event.target.value })} /></label>
                    <label><span>Категория</span><select value={edit.category} onChange={(event) => setEdit({ ...edit, category: event.target.value })}>{Object.entries(categoryLabels).map(([code, label]) => <option key={code} value={code}>{label}</option>)}</select></label>
                    <label><span>Уровень</span><select value={edit.level} onChange={(event) => setEdit({ ...edit, level: event.target.value })}>{Object.entries(levelLabels).map(([code, label]) => <option key={code} value={code}>{label}</option>)}</select></label>
                    <label><span>Порядок</span><input required type="number" min="1" value={edit.position} onChange={(event) => setEdit({ ...edit, position: event.target.value })} /></label>
                    <label><span>Срок подтверждения, дней</span><input required type="number" min="0" value={edit.validityDays} onChange={(event) => setEdit({ ...edit, validityDays: event.target.value })} /></label>
                    <label><span>Статус</span><select value={edit.status} onChange={(event) => setEdit({ ...edit, status: event.target.value })}><option value="active">Активен</option><option value="inactive">Неактивен</option></select></label>
                    <label className="stage-form-wide"><span>Краткое описание</span><textarea rows="2" value={edit.description} onChange={(event) => setEdit({ ...edit, description: event.target.value })} /></label>
                    <label className="stage-form-wide"><span>Критерии</span><textarea required rows="4" value={edit.criteriaText} onChange={(event) => setEdit({ ...edit, criteriaText: event.target.value })} placeholder="Каждый критерий с новой строки" /></label>
                    <EvidenceSelector value={edit.evidenceTypes} onChange={(evidenceTypes) => setEdit({ ...edit, evidenceTypes })} />
                    <label className="stage-form-wide"><span>Причина изменения</span><textarea required minLength="10" rows="2" value={edit.reason} onChange={(event) => setEdit({ ...edit, reason: event.target.value })} placeholder="Кратко объясните решение" /></label>
                  </div>
                  <div className="stage-item-actions"><button className="button button-primary" type="submit">Сохранить изменения</button><button className="button button-secondary" type="button" onClick={() => setEditingId("")}>Отменить</button></div>
                </form>
              ) : (
                <>
                  <div className="stage-item-main">
                    <span className="stage-position">{skill.position}</span>
                    <div>
                      <span className="eyebrow">{categoryLabels[skill.category]} · {levelLabels[skill.level]}</span>
                      <h3>{skill.title}</h3>
                      <p>{skill.description || "Без описания"}</p>
                      <div className="skill-tags"><span>{categoryLabels[skill.category]}</span><span>{levelLabels[skill.level]}</span><span>{skill.validityDays ? `${skill.validityDays} дн.` : "Бессрочно"}</span></div>
                    </div>
                    <span className={`stage-catalog-status status-${skill.status}`}>{skill.status === "active" ? "Активен" : skill.status === "inactive" ? "Неактивен" : "Архив"}</span>
                  </div>
                  <div className="skill-details-grid">
                    <div><strong>Критерии</strong><ul>{skill.criteria.map((criterion) => <li key={criterion}>{criterion}</li>)}</ul></div>
                    <div><strong>Доказательства</strong><p>{skill.evidenceTypes.map((item) => evidenceLabels[item]).join(" · ")}</p></div>
                  </div>
                  <div className="stage-item-footer">
                    <span>{linkedSkillIds.has(skill.id) ? "Используется в комплектах" : "Не связан с комплектом"}</span>
                    {skill.status !== "archived" && <div className="stage-item-actions"><button className="button button-secondary" type="button" onClick={() => beginEdit(skill)}>Изменить</button></div>}
                  </div>
                  {skill.status !== "archived" && !linkedSkillIds.has(skill.id) && <div className="stage-archive-row"><input minLength="10" value={archiveReason[skill.id] ?? ""} onChange={(event) => setArchiveReason({ ...archiveReason, [skill.id]: event.target.value })} placeholder="Почему навык больше не нужен" /><button className="button button-ghost" type="button" disabled={state.pending === `archive-${skill.id}`} onClick={() => archive(skill)}>Архивировать</button></div>}
                </>
              )}
            </article>
          ))}
        </div>
      </section>
      {state.error && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{state.error}</span></div>}
      {state.message && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{state.message}</span></div>}
    </div>
  );
}
