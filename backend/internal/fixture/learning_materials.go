package fixture

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

const LearningMaterialCatalogSource = "unicraft-2026-07-23"

type LearningMaterial struct {
	ID                string   `json:"id"`
	Slug              string   `json:"slug"`
	CourseID          string   `json:"courseId"`
	CourseSlug        string   `json:"courseSlug"`
	CourseTitle       string   `json:"courseTitle"`
	Category          string   `json:"category"`
	Title             string   `json:"title"`
	Summary           string   `json:"summary"`
	MaterialType      string   `json:"materialType"`
	Required          bool     `json:"required"`
	Position          int      `json:"position"`
	EstimatedMinutes  int      `json:"estimatedMinutes"`
	Tags              []string `json:"tags"`
	Content           []string `json:"content"`
	SourceMaterialKey string   `json:"sourceMaterialKey"`
	SourceVersion     string   `json:"sourceVersion"`
	ReviewStatus      string   `json:"reviewStatus"`
}

type LearningMaterialFilter struct {
	Query        string
	CourseID     string
	Category     string
	MaterialType string
}

type LearningMaterialStore struct {
	mu    sync.RWMutex
	items map[string]LearningMaterial
}

func NewLearningMaterialStore() *LearningMaterialStore {
	return NewLearningMaterialStoreWithItems(DefaultLearningMaterials())
}

func NewLearningMaterialStoreWithItems(items []LearningMaterial) *LearningMaterialStore {
	values := make(map[string]LearningMaterial, len(items))
	for _, item := range items {
		values[item.ID] = item
	}
	return &LearningMaterialStore{items: values}
}

func (store *LearningMaterialStore) ListLearningMaterials(filter LearningMaterialFilter) ([]LearningMaterial, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	items := make([]LearningMaterial, 0, len(store.items))
	for _, item := range store.items {
		if filter.CourseID != "" && item.CourseID != filter.CourseID {
			continue
		}
		if filter.Category != "" && item.Category != filter.Category {
			continue
		}
		if filter.MaterialType != "" && item.MaterialType != filter.MaterialType {
			continue
		}
		searchable := strings.ToLower(strings.Join(append([]string{item.Title, item.Summary, item.Category, item.CourseTitle}, item.Tags...), " "))
		if query != "" && !strings.Contains(searchable, query) {
			continue
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CourseID == items[j].CourseID {
			return items[i].Position < items[j].Position
		}
		return items[i].CourseTitle < items[j].CourseTitle
	})
	return items, nil
}

func (store *LearningMaterialStore) GetLearningMaterial(id string) (LearningMaterial, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.items[id]
	return item, ok, nil
}

func DefaultLearningMaterials() []LearningMaterial {
	type courseSeed struct {
		id, slug, title, category, sourcePrefix string
		tags                                    []string
		materials                               []struct {
			title   string
			content []string
		}
	}
	seeds := []courseSeed{
		{"COURSE-ORG", "work-organization", "Организация работы оклейщика", "Рабочие процессы", "02-work-organization", []string{"команда", "дисциплина"}, []struct {
			title   string
			content []string
		}{
			{"Производственные обязанности", []string{"Работать по заданию руководителя производства и стандарту качества.", "До начала работ фиксировать дефекты автомобиля.", "После работ вернуть элементы автомобиля в штатное состояние."}},
			{"Организация дня", []string{"До 17:00 зафиксировать готовность незавершённой работы и прогноз завершения.", "Закрытие смены и завершение автомобиля фиксируются раздельно."}},
			{"Принципы и командная работа", []string{"Добросовестность, уважение, открытость, доверие, взаимопомощь и ответственность.", "Общий результат требует понятного распределения ролей."}},
		}},
		{"COURSE-PROBATION", "probation-and-practice", "Апробация и испытательный срок", "Траектория сотрудника", "08-probation", []string{"стажировка", "аттестация"}, []struct {
			title   string
			content []string
		}{
			{"Первый практический день", []string{"Вводная беседа выявляет пробелы в знаниях.", "Практика прямого и фигурного реза выполняется без повреждения ЛКП."}},
			{"Контрольные дни", []string{"Контрольные точки фиксируют плановое и фактическое время.", "Индивидуальный план разбирается с сотрудником."}},
			{"Правила попыток", []string{"Исходная оценка попытки не переписывается.", "Следующий коэффициент назначается только после аттестации."}},
		}},
		{"COURSE-TOOLS", "tools", "Рабочие инструменты", "Оснащение", "03-tools", []string{"инструменты", "СИЗ"}, []struct {
			title   string
			content []string
		}{
			{"Основной комплект", []string{"Ракель, сгон, ножи, съёмники и фен применяются по назначению.", "Использованные лезвия помещаются в безопасный контейнер."}},
			{"Безопасная работа с инструментом", []string{"Опасный инструмент связан с инструктажем и допуском.", "Состояние инструмента проверяется до начала работы."}},
			{"Цифровой учёт", []string{"Фиксируются маркировка, владелец, пользователь, состояние, выдача и возврат.", "Шаблон комплекта версионируется отдельно."}},
		}},
		{"COURSE-SAFETY", "safety", "Техника безопасности и первая помощь", "Обязательный допуск", "04-safety", []string{"безопасность", "первая помощь"}, []struct {
			title   string
			content []string
		}{
			{"Безопасная работа", []string{"Химия хранится в специальной промаркированной таре.", "Нож хранится в чехле и специальном отделении сумки."}},
			{"Алгоритм первой помощи", []string{"Оценить обстановку, сознание и дыхание.", "Вызвать помощь по номеру 103 или 112.", "Контролировать состояние до передачи специалистам."}},
			{"Аптечка", []string{"Комплектация аптечки учитывается по утверждённой версии.", "Медицинские указания публикуются после проверки специалистом."}},
		}},
		{"COURSE-QUALITY", "quality-standards", "Стандарты качества и оценки", "Контроль качества", "05-quality-standards", []string{"качество", "дефекты"}, []struct {
			title   string
			content []string
		}{
			{"Качественная работа", []string{"Соблюдён технологический процесс и при быстром осмотре не видны дефекты.", "Проверка содержит фото, место дефекта и комментарий."}},
			{"Справочник дефектов", []string{"Критерий качества и результат попытки хранятся раздельно.", "Дефекты классифицируются по тяжести."}},
			{"Отметка качества 1–5", []string{"Шкала качества 1–5 не заменяет оценку практики 0–10.", "Финансовые и кадровые решения принимает уполномоченный человек."}},
		}},
		{"COURSE-QUALIFICATION", "qualification-and-mentoring", "Квалификации и внутреннее обучение", "Развитие", "07-qualification", []string{"коэффициенты", "наставничество"}, []struct {
			title   string
			content []string
		}{
			{"Принципы обучения", []string{"Обучение проходит в безопасной среде.", "Наставник показывает алгоритм и помогает разобрать ошибки."}},
			{"Форматы наставничества", []string{"Доступны самообучение, мастер-класс, обучение в паре, аудит и P2P.", "Формат выбирается по цели развития."}},
			{"Переход между коэффициентами", []string{"Учебный прогресс не меняет коэффициент автоматически.", "Переход оформляется после успешной аттестации."}},
		}},
	}
	items := make([]LearningMaterial, 0, 18)
	position := 0
	for _, course := range seeds {
		for index, material := range course.materials {
			position++
			sourceKey := course.sourcePrefix + ":" + leftPad3(index+1)
			id := course.id + "-MAT-" + leftPad2(index+1)
			items = append(items, LearningMaterial{
				ID: id, Slug: course.slug + "-" + leftPad2(index+1), CourseID: course.id,
				CourseSlug: course.slug, CourseTitle: course.title, Category: course.category,
				Title: material.title, Summary: material.content[0], MaterialType: "text",
				Required: true, Position: position, EstimatedMinutes: maxInt(5, len(material.content)*3),
				Tags: append([]string(nil), course.tags...), Content: append([]string(nil), material.content...),
				SourceMaterialKey: sourceKey, SourceVersion: LearningMaterialCatalogSource, ReviewStatus: "reviewed",
			})
		}
	}
	return items
}

func leftPad2(value int) string { return fmt.Sprintf("%02d", value) }

func leftPad3(value int) string { return fmt.Sprintf("%03d", value) }

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}
