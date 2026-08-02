"use client";

import { useEffect, useMemo, useState } from "react";
import { Icon } from "./Icons";
import { ToastNotice } from "./ToastNotice";

const STORAGE_KEY = "wrapper-payroll-v2";
const money = { format: (value) => `${new Intl.NumberFormat("ru-RU", { maximumFractionDigits: 0 }).format(value)} руб.` };
const paymentTypeLabels = { salary: "Зарплата", mentoring: "Наставничество", curating: "Кураторство", bonus: "Премия" };
const monthLabel = new Intl.DateTimeFormat("ru-RU", { month: "long", year: "numeric" });

function defaultPayroll(employees) {
  const base = [4000, 4500, 5000, 5500, 6000];
  return Object.fromEntries(employees.map((employee, index) => [employee.id, {
    salary: Number(employee.salaryByn ?? base[index % base.length]),
    mentorSupplementByn: Number(employee.mentorSupplementByn ?? (employee.isMentor ? 720 : 0)),
    version: 1, payments: [],
  }]));
}

export function PayrollAdminClient({ employees }) {
  const [payroll, setPayroll] = useState(() => defaultPayroll(employees));
  const [query, setQuery] = useState("");
  const [selectedId, setSelectedId] = useState(employees[0]?.id ?? "");
  const [editSalary, setEditSalary] = useState("");
  const [salaryReason, setSalaryReason] = useState("");
  const [payment, setPayment] = useState({ amount: "", period: new Date().toISOString().slice(0, 7), type: "salary", note: "" });
  const [message, setMessage] = useState("");

  useEffect(() => {
    try {
      const saved = window.localStorage.getItem(STORAGE_KEY);
      if (saved) setPayroll((current) => {
        const persisted = JSON.parse(saved);
        return Object.fromEntries(Object.entries(current).map(([employeeId, record]) => [employeeId, {
          ...record,
          ...(persisted[employeeId] ?? {}),
          mentorSupplementByn: record.mentorSupplementByn,
        }]));
      });
    } catch { /* use defaults */ }
  }, []);

  function persist(next) {
    setPayroll(next);
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  }

  const visibleEmployees = useMemo(() => {
    const value = query.trim().toLowerCase();
    return employees.filter((employee) => !value || `${employee.displayName} ${employee.id} ${employee.branch?.name ?? employee.branchId ?? ""}`.toLowerCase().includes(value));
  }, [employees, query]);
  const selected = employees.find((employee) => employee.id === selectedId) ?? visibleEmployees[0];
  const record = selected ? payroll[selected.id] ?? { salary: 0, version: 1, payments: [] } : null;
  const selectedTotal = record ? Number(record.salary || 0) + Number(record.mentorSupplementByn || 0) : 0;
  const allPayments = Object.values(payroll).flatMap((item) => item.payments ?? []);
  const paidTotal = allPayments.reduce((sum, item) => sum + item.amount, 0);

  function selectEmployee(employee) {
    setSelectedId(employee.id); setEditSalary(""); setSalaryReason(""); setMessage("");
  }

  function saveSalary(event) {
    event.preventDefault();
    const value = Number(editSalary);
    if (!Number.isFinite(value) || value < 4000 || value > 6000 || salaryReason.trim().length < 3) { setMessage("Укажите зарплату от 4 000 до 6 000 рублей и причину изменения."); return; }
    const next = { ...payroll, [selected.id]: { ...record, salary: value, version: record.version + 1 } };
    persist(next); setEditSalary(""); setSalaryReason(""); setMessage("Зарплата сотрудника обновлена.");
  }

  function addPayment(event) {
    event.preventDefault();
    const amount = Number(payment.amount);
    if (!Number.isFinite(amount) || amount <= 0 || !payment.period) { setMessage("Укажите сумму и период выплаты."); return; }
    const entry = { id: `PAY-${Date.now()}`, employeeId: selected.id, employeeName: selected.displayName, amount, period: payment.period, type: payment.type, note: payment.note.trim(), paidAt: new Date().toISOString() };
    const next = { ...payroll, [selected.id]: { ...record, payments: [entry, ...(record.payments ?? [])], version: record.version + 1 } };
    persist(next); setPayment((current) => ({ ...current, amount: "", note: "" })); setMessage("Выплата добавлена в историю.");
  }

  return <main className="page payroll-page">
    <header className="page-header"><div><h1>Зарплата</h1><p>Ставки сотрудников, автоматические доплаты и история выплат.</p></div></header>
    <div className="payroll-stats"><div><span>Сотрудников</span><strong>{employees.length}</strong></div><div><span>Фонд с доплатами</span><strong>{money.format(Object.values(payroll).reduce((sum, item) => sum + Number(item.salary || 0) + Number(item.mentorSupplementByn || 0), 0))}</strong></div><div><span>Выплачено</span><strong>{money.format(paidTotal)}</strong></div></div>
    <ToastNotice message={message} kind={message.startsWith("Укажите") ? "error" : "success"} onClose={() => setMessage("")} />
    <div className="payroll-layout">
      <section className="panel payroll-employees">
        <label className="payroll-search"><Icon name="search" size={17}/><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Найти сотрудника"/></label>
        <div className="payroll-employee-list">{visibleEmployees.map((employee) => <button type="button" className={`payroll-employee ${selected?.id === employee.id ? "is-active" : ""}`} key={employee.id} onClick={() => selectEmployee(employee)}><span className="avatar">{employee.displayName.split(" ").map((part) => part[0]).slice(0,2).join("")}</span><span><strong>{employee.displayName}</strong><small>{employee.isMentor ? "Наставник · " : ""}{employee.jobTitleLabel ?? employee.jobTitle ?? "Сотрудник"}</small></span><b>{money.format(Number(payroll[employee.id]?.salary ?? 0) + Number(payroll[employee.id]?.mentorSupplementByn ?? 0))}</b></button>)}</div>
      </section>
      {selected && record && <div className="payroll-detail">
        <section className="panel payroll-current"><div className="section-heading"><div><h2>{selected.displayName}</h2><p className="payroll-section-caption">Итого к начислению</p></div><strong className="payroll-amount">{money.format(selectedTotal)}</strong></div>
          {record.mentorSupplementByn > 0 && <div className="form-notice" role="status"><Icon name="users" size={18}/><span>Базовая зарплата: <strong>{money.format(record.salary)}</strong> · Доплата за наставничество: <strong>{money.format(record.mentorSupplementByn)}</strong></span></div>}
          <form className="payroll-form" onSubmit={saveSalary}><label>Новая зарплата<input type="number" min="4000" max="6000" step="100" value={editSalary} onChange={(event) => setEditSalary(event.target.value)} placeholder={String(record.salary)}/></label><label>Причина изменения<input value={salaryReason} onChange={(event) => setSalaryReason(event.target.value)} placeholder="Индексация, новая должность…"/></label><button className="button button-primary">Сохранить ставку</button></form>
        </section>
        <section className="panel payroll-payment"><div className="section-heading"><div><h2>Добавить фактическую выплату</h2></div></div><form className="payroll-form payroll-payment-form" onSubmit={addPayment}><label>Сумма<input type="number" min="1" step="100" value={payment.amount} onChange={(event) => setPayment({...payment, amount:event.target.value})} required/></label><label>Период<input type="month" value={payment.period} onChange={(event) => setPayment({...payment, period:event.target.value})} required/></label><label>Вид выплаты<select value={payment.type} onChange={(event) => setPayment({...payment, type:event.target.value})}>{Object.entries(paymentTypeLabels).map(([value, label]) => <option value={value} key={value}>{label}</option>)}</select></label><label>Комментарий<input value={payment.note} onChange={(event) => setPayment({...payment, note:event.target.value})} placeholder="Аванс, итоговая выплата…"/></label><button className="button button-primary">Добавить выплату</button></form></section>
        <section className="panel payroll-history"><div className="section-heading"><div><h2>История фактических выплат</h2></div><span className="status-badge">{record.payments.length}</span></div>{record.payments.length ? <div className="payroll-history-list">{record.payments.map((item) => <article key={item.id}><span>{monthLabel.format(new Date(`${item.period}-01T00:00:00`))}</span><strong>{money.format(item.amount)}</strong><small><b>{paymentTypeLabels[item.type] ?? paymentTypeLabels.salary}</b>{item.note ? ` · ${item.note}` : ""}</small><time>{new Date(item.paidAt).toLocaleDateString("ru-RU")}</time></article>)}</div> : <div className="payroll-empty"><Icon name="history" size={22}/><span>Выплат пока нет</span></div>}</section>
      </div>}
    </div>
  </main>;
}
