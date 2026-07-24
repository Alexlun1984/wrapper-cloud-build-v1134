"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { toErrorMessage } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { businessRules, OperationStatus } from "@/lib/api/statuses";
import { Icon } from "./Icons";
import { useAuth } from "./AuthProvider";

function formatSize(bytes) {
  return `${(bytes / (1024 * 1024)).toFixed(1)} МБ`;
}

export function PracticeSubmissionClient({ task }) {
  const router = useRouter();
  const { user } = useAuth();
  const [comment, setComment] = useState("");
  const [photos, setPhotos] = useState([]);
  const [operation, setOperation] = useState({ status: OperationStatus.IDLE, message: "" });
  const submitted = operation.status === OperationStatus.COMPLETED;
  const isPending = operation.status === OperationStatus.PENDING;
  const canSubmit = user?.role === "employee" && user?.id === task.employee.id;

  function selectPhotos(event) {
    const selected = Array.from(event.target.files ?? []);
    if (selected.length > businessRules.practiceSubmission.maximumFiles) {
      setOperation({ status: OperationStatus.FAILED, message: "Можно приложить не более 5 фотографий." });
      event.target.value = "";
      setPhotos([]);
      return;
    }
    const invalid = selected.find((file) => !businessRules.practiceSubmission.allowedMimeTypes.includes(file.type) || file.size > businessRules.practiceSubmission.maximumFileBytes);
    if (invalid) {
      setOperation({ status: OperationStatus.FAILED, message: `${invalid.name}: допустимы JPEG, PNG или WebP до 10 МБ.` });
      event.target.value = "";
      setPhotos([]);
      return;
    }
    setPhotos(selected);
    setOperation({ status: OperationStatus.IDLE, message: "" });
  }

  async function submit(event) {
    event.preventDefault();
    if (isPending || submitted) return;
    if (!photos.length) {
      setOperation({ status: OperationStatus.FAILED, message: "Приложите хотя бы одну фотографию." });
      return;
    }
    setOperation({ status: OperationStatus.PENDING, message: "" });
    try {
      const response = await developmentRepository.submitPracticeAttempt(task.id, {
        comment: comment.trim(),
        photos,
        expectedVersion: task.version,
      });
      setOperation({
        status: OperationStatus.COMPLETED,
        message: `Попытка отправлена мастеру. Версия задания: ${response.data.version}.`,
      });
      router.refresh();
    } catch (error) {
      setOperation({ status: OperationStatus.FAILED, message: toErrorMessage(error) });
    }
  }

  return (
    <div className="review-layout">
      <section className="review-main panel">
        <div className="section-heading">
          <div><span className="eyebrow">Отправка сотрудником</span><h2>Результат практики</h2></div>
          <span className="muted-count">{photos.length}/5</span>
        </div>
        <form className="submission-form" onSubmit={submit}>
          <label className="upload-zone">
            <Icon name="image" size={28} />
            <strong>Добавьте фотографии результата</strong>
            <span>JPEG, PNG или WebP · не более 5 файлов · каждый до 10 МБ</span>
            <input
              required
              type="file"
              accept="image/jpeg,image/png,image/webp"
              multiple
              disabled={isPending || submitted || !canSubmit}
              onChange={selectPhotos}
            />
          </label>
          {photos.length > 0 && <div className="selected-files">
            {photos.map((photo) => <div key={`${photo.name}-${photo.lastModified}`}><Icon name="image" size={17} /><span><strong>{photo.name}</strong><small>{formatSize(photo.size)}</small></span></div>)}
          </div>}
          <label className="comment-field">
            <span>Комментарий сотрудника</span>
            <textarea required rows="4" value={comment} disabled={isPending || submitted || !canSubmit} onChange={(event) => setComment(event.target.value)} placeholder="Кратко опишите выполненную работу и результат" />
            <small>После отправки изменить фотографии или комментарий нельзя.</small>
          </label>
          {operation.status === OperationStatus.FAILED && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.message}</span></div>}
          {!canSubmit && <div className="form-notice notice-error" role="alert"><Icon name="shield" size={19} /><span>Отправить попытку может только сотрудник, которому назначено это задание.</span></div>}
          {submitted && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div>}
          <div className="review-actions">
            <button className="button button-primary" type="submit" disabled={isPending || submitted || !canSubmit}>
              {isPending ? "Отправка…" : submitted ? "Отправлено" : "Отправить мастеру"} <Icon name="check" size={17} />
            </button>
          </div>
        </form>
      </section>
      <aside className="review-aside">
        <section className="panel compact-panel">
          <span className="eyebrow">Условия отправки</span>
          <dl className="detail-list">
            <div><dt>Фотографии</dt><dd>1–5</dd></div>
            <div><dt>Размер</dt><dd>до 10 МБ</dd></div>
            <div><dt>Комментарий</dt><dd>обязателен</dd></div>
            <div><dt>Редактирование</dt><dd>недоступно</dd></div>
          </dl>
        </section>
      </aside>
    </div>
  );
}
