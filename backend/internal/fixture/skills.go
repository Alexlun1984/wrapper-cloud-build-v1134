package fixture

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	SkillCatalogActive   = "active"
	SkillCatalogInactive = "inactive"
	SkillCatalogArchived = "archived"
)

var skillIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,63}$`)

var skillCategories = map[string]bool{
	"safety": true, "preparation": true, "application": true, "finishing": true,
	"quality": true, "soft": true, "leadership": true,
}

var skillLevels = map[string]bool{
	"basic": true, "intermediate": true, "advanced": true, "expert": true,
}

var skillEvidenceTypes = map[string]bool{
	"photo": true, "video": true, "checklist": true, "practical_review": true, "attestation": true,
}

type Skill struct {
	ID            string   `json:"id"`
	Code          string   `json:"code"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Category      string   `json:"category"`
	Level         string   `json:"level"`
	Criteria      []string `json:"criteria"`
	EvidenceTypes []string `json:"evidenceTypes"`
	ValidityDays  int      `json:"validityDays"`
	Position      int      `json:"position"`
	Status        string   `json:"status"`
	Version       int      `json:"version"`
	CreatedAt     string   `json:"createdAt"`
	UpdatedAt     string   `json:"updatedAt"`
}

type SkillKit struct {
	ID                 string   `json:"id"`
	Code               string   `json:"code"`
	Title              string   `json:"title"`
	Description        string   `json:"description"`
	Position           int      `json:"position"`
	SkillIDs           []string `json:"skillIds"`
	ConfirmationStatus string   `json:"confirmationStatus"`
	SourceRef          string   `json:"sourceRef"`
	Status             string   `json:"status"`
	Version            int      `json:"version"`
	CreatedAt          string   `json:"createdAt"`
	UpdatedAt          string   `json:"updatedAt"`
}

type SkillCreateInput struct {
	ID            string   `json:"id"`
	Code          string   `json:"code"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Category      string   `json:"category"`
	Level         string   `json:"level"`
	Criteria      []string `json:"criteria"`
	EvidenceTypes []string `json:"evidenceTypes"`
	ValidityDays  int      `json:"validityDays"`
	Position      int      `json:"position"`
	Reason        string   `json:"reason"`
}

type SkillUpdateInput struct {
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Category        string   `json:"category"`
	Level           string   `json:"level"`
	Criteria        []string `json:"criteria"`
	EvidenceTypes   []string `json:"evidenceTypes"`
	ValidityDays    int      `json:"validityDays"`
	Position        int      `json:"position"`
	Status          string   `json:"status"`
	Reason          string   `json:"reason"`
	ExpectedVersion int      `json:"expectedVersion"`
}

type SkillArchiveInput struct {
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type SkillOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
	Archived    bool   `json:"archived,omitempty"`
}

type SkillStore struct {
	mu        sync.RWMutex
	skills    map[string]Skill
	kits      map[string]SkillKit
	employees *EmployeeStore
	audit     *PracticalTaskStore
}

type CatalogStore struct {
	*StageStore
	*SkillStore
	*CoefficientStore
	*LearningMaterialStore
	*LearningCatalogStore
	*LearningTestStore
}

func NewCatalogStore(employees *EmployeeStore, audit *PracticalTaskStore) *CatalogStore {
	materials := NewLearningMaterialStoreWithAudit(audit)
	return &CatalogStore{
		StageStore:            NewStageStore(employees, audit),
		SkillStore:            NewSkillStore(employees, audit),
		CoefficientStore:      NewCoefficientStore(audit),
		LearningMaterialStore: materials,
		LearningCatalogStore:  NewLearningCatalogStore(materials, audit),
		LearningTestStore:     NewLearningTestStore(employees, audit),
	}
}

func NewSkillStore(employees *EmployeeStore, audit *PracticalTaskStore) *SkillStore {
	skills, kits := defaultSkillsAndKits()
	return newSkillStore(skills, kits, employees, audit)
}

func NewSkillStoreWithItems(skills []Skill, kits []SkillKit) *SkillStore {
	return newSkillStore(skills, kits, nil, nil)
}

func newSkillStore(skills []Skill, kits []SkillKit, employees *EmployeeStore, audit *PracticalTaskStore) *SkillStore {
	skillMap := make(map[string]Skill, len(skills))
	for _, item := range skills {
		skillMap[item.ID] = item
	}
	kitMap := make(map[string]SkillKit, len(kits))
	for _, item := range kits {
		kitMap[item.ID] = item
	}
	return &SkillStore{skills: skillMap, kits: kitMap, employees: employees, audit: audit}
}

func defaultSkillsAndKits() ([]Skill, []SkillKit) {
	now := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	skills := []Skill{
		{ID: "SKILL-WORKSPACE-SAFETY", Code: "WORKSPACE_SAFETY", Title: "Безопасность рабочего места", Description: "Подготовка безопасной рабочей зоны, инструмента и средств защиты.", Category: "safety", Level: "basic", Criteria: []string{"Рабочая зона освобождена и защищена", "Инструмент и средства защиты подготовлены"}, EvidenceTypes: []string{"checklist", "practical_review"}, Position: 1, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "SKILL-SURFACE-PREP", Code: "SURFACE_PREPARATION", Title: "Подготовка поверхности", Description: "Очистка, обезжиривание и финальный контроль поверхности перед оклейкой.", Category: "preparation", Level: "basic", Criteria: []string{"Загрязнения удалены", "Поверхность обезжирена без остатка состава", "Выполнен визуальный контроль"}, EvidenceTypes: []string{"photo", "checklist", "practical_review"}, Position: 2, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "SKILL-FLAT-APPLICATION", Code: "FLAT_APPLICATION", Title: "Оклейка плоской поверхности", Description: "Позиционирование и нанесение плёнки на плоский элемент без дефектов.", Category: "application", Level: "basic", Criteria: []string{"Плёнка позиционирована без перекоса", "На рабочей поверхности нет складок и пузырей"}, EvidenceTypes: []string{"photo", "video", "practical_review"}, Position: 3, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "SKILL-EDGE-FINISH", Code: "EDGE_FINISHING", Title: "Обработка кромок", Description: "Подворот, прогрев и завершение кромок по стандарту качества.", Category: "finishing", Level: "intermediate", Criteria: []string{"Кромка равномерно подвернута", "Финишный прогрев выполнен без повреждения плёнки"}, EvidenceTypes: []string{"photo", "practical_review"}, Position: 4, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "SKILL-DEFECT-CONTROL", Code: "DEFECT_CONTROL", Title: "Контроль дефектов", Description: "Самостоятельное выявление складок, заломов, пузырей и загрязнений до сдачи работы.", Category: "quality", Level: "intermediate", Criteria: []string{"Проведён осмотр всей рабочей поверхности", "Выявленные дефекты устранены или зафиксированы"}, EvidenceTypes: []string{"photo", "checklist", "practical_review"}, Position: 5, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "SKILL-HOOD-FULL", Code: "HOOD_FULL", Title: "Оклейка капота целиком", Description: "Самостоятельная оклейка целого капота с соблюдением требований к поверхности и кромкам.", Category: "application", Level: "intermediate", Criteria: []string{"Полотно уложено без видимых дефектов", "Геометрия и кромки соответствуют стандарту"}, EvidenceTypes: []string{"photo", "video", "practical_review"}, Position: 6, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "SKILL-MIRROR", Code: "MIRROR_APPLICATION", Title: "Оклейка зеркала", Description: "Оклейка элемента со сложной криволинейной геометрией.", Category: "application", Level: "advanced", Criteria: []string{"Плёнка сформована без перегрева", "Стыки и кромки соответствуют стандарту"}, EvidenceTypes: []string{"photo", "video", "practical_review"}, Position: 7, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "SKILL-BUMPER", Code: "BUMPER_APPLICATION", Title: "Оклейка бампера", Description: "Оклейка сложного объёмного элемента с контролем натяжения и зон риска.", Category: "application", Level: "advanced", Criteria: []string{"Натяжение распределено без критических напряжений", "Углубления и кромки обработаны по стандарту"}, EvidenceTypes: []string{"photo", "video", "practical_review"}, Position: 8, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "SKILL-REAR-FENDER", Code: "REAR_FENDER_FULL", Title: "Оклейка заднего крыла целиком", Description: "Оклейка крупного сложного элемента с контролем сопряжений.", Category: "application", Level: "advanced", Criteria: []string{"Рабочая поверхность оклеена без дефектов", "Сопряжения и кромки завершены по стандарту"}, EvidenceTypes: []string{"photo", "video", "practical_review"}, Position: 9, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "SKILL-TEAMWORK", Code: "TEAMWORK", Title: "Командная работа", Description: "Согласованное выполнение общей работы, передача статуса и соблюдение распределения ролей.", Category: "soft", Level: "advanced", Criteria: []string{"Роль и границы ответственности соблюдены", "Статус и риски своевременно сообщены команде"}, EvidenceTypes: []string{"practical_review", "attestation"}, Position: 10, Status: SkillCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
	}
	kits := []SkillKit{
		{ID: "KIT-K21", Code: "K2.1", Title: "Комплект К2.1", Description: "Базовая подготовка и нанесение на простую поверхность.", Position: 1, SkillIDs: []string{"SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-FLAT-APPLICATION"}, ConfirmationStatus: "requires_catalog_owner_review", SourceRef: "domain-dictionaries.json", Status: "active", Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "KIT-K31", Code: "K3.1", Title: "Комплект К3.1", Description: "Работа с целым элементом и подтверждение качества кромок.", Position: 2, SkillIDs: []string{"SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-FLAT-APPLICATION", "SKILL-EDGE-FINISH", "SKILL-DEFECT-CONTROL", "SKILL-HOOD-FULL"}, ConfirmationStatus: "confirmed_in_qualification_source", SourceRef: "qualification-source", Status: "active", Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "KIT-K4", Code: "K4", Title: "Комплект К4", Description: "Переход к сложной криволинейной геометрии.", Position: 3, SkillIDs: []string{"SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-EDGE-FINISH", "SKILL-DEFECT-CONTROL", "SKILL-HOOD-FULL", "SKILL-MIRROR"}, ConfirmationStatus: "confirmed_in_learning_source", SourceRef: "learning-source", Status: "active", Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "KIT-K6", Code: "K6", Title: "Комплект К6", Description: "Сложные объёмные и крупные элементы автомобиля.", Position: 4, SkillIDs: []string{"SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-EDGE-FINISH", "SKILL-DEFECT-CONTROL", "SKILL-HOOD-FULL", "SKILL-MIRROR", "SKILL-BUMPER", "SKILL-REAR-FENDER"}, ConfirmationStatus: "confirmed_in_qualification_source", SourceRef: "qualification-source", Status: "active", Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "KIT-K61", Code: "K6.1", Title: "Комплект К6.1", Description: "Расширенный комплект К6; окончательный состав требует подтверждения владельца каталога.", Position: 5, SkillIDs: []string{"SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-EDGE-FINISH", "SKILL-DEFECT-CONTROL", "SKILL-HOOD-FULL", "SKILL-MIRROR", "SKILL-BUMPER", "SKILL-REAR-FENDER", "SKILL-TEAMWORK"}, ConfirmationStatus: "requires_catalog_owner_review", SourceRef: "domain-dictionaries.json", Status: "active", Version: 1, CreatedAt: now, UpdatedAt: now},
	}
	return skills, kits
}

func (store *SkillStore) ListSkills(includeArchived bool) ([]Skill, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]Skill, 0, len(store.skills))
	for _, skill := range store.skills {
		if !includeArchived && skill.Status == SkillCatalogArchived {
			continue
		}
		items = append(items, skill)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Position == items[j].Position {
			return items[i].ID < items[j].ID
		}
		return items[i].Position < items[j].Position
	})
	return items, nil
}

func (store *SkillStore) GetSkill(id string) (Skill, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	skill, ok := store.skills[id]
	return skill, ok, nil
}

func (store *SkillStore) ListSkillKits() ([]SkillKit, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]SkillKit, 0, len(store.kits))
	for _, kit := range store.kits {
		items = append(items, kit)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Position == items[j].Position {
			return items[i].ID < items[j].ID
		}
		return items[i].Position < items[j].Position
	})
	return items, nil
}

func (store *SkillStore) GetSkillKit(id string) (SkillKit, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	kit, ok := store.kits[id]
	return kit, ok, nil
}

func (store *SkillStore) CreateSkill(input SkillCreateInput, actor ReviewActor, now time.Time) (SkillOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateSkillActor(actor); err != nil {
		return SkillOperationResult{}, err
	}
	id := strings.ToUpper(strings.TrimSpace(input.ID))
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	if !skillIDPattern.MatchString(id) || code == "" {
		return SkillOperationResult{}, practiceError("validation_error", "ID и код навыка обязательны; ID содержит 3–64 заглавных латинских символа, цифры, дефис или подчёркивание.")
	}
	if _, exists := store.skills[id]; exists {
		return SkillOperationResult{}, practiceError("already_exists", "Навык с таким ID уже существует.")
	}
	for _, item := range store.skills {
		if strings.EqualFold(item.Code, code) {
			return SkillOperationResult{}, practiceError("already_exists", "Навык с таким кодом уже существует.")
		}
	}
	criteria, evidence, err := validateSkillFields(input.Title, input.Description, input.Category, input.Level, input.Criteria, input.EvidenceTypes, input.ValidityDays, input.Position, input.Reason)
	if err != nil {
		return SkillOperationResult{}, err
	}
	timestamp := now.UTC().Format(time.RFC3339Nano)
	skill := Skill{
		ID: id, Code: code, Title: strings.TrimSpace(input.Title), Description: strings.TrimSpace(input.Description),
		Category: strings.TrimSpace(input.Category), Level: strings.TrimSpace(input.Level),
		Criteria: criteria, EvidenceTypes: evidence, ValidityDays: input.ValidityDays, Position: input.Position,
		Status: SkillCatalogActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
	}
	store.skills[id] = skill
	result := SkillOperationResult{OperationID: fmt.Sprintf("skill-create-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: 1}
	store.appendSkillAudit(result, "skill_created", actor, nil, skill, input.Reason, now)
	return result, nil
}

func (store *SkillStore) UpdateSkill(id string, input SkillUpdateInput, actor ReviewActor, now time.Time) (SkillOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateSkillActor(actor); err != nil {
		return SkillOperationResult{}, err
	}
	skill, exists := store.skills[id]
	if !exists {
		return SkillOperationResult{}, practiceError("not_found", fmt.Sprintf("skill %q not found", id))
	}
	if skill.Status == SkillCatalogArchived {
		return SkillOperationResult{}, practiceError("version_conflict", "Архивный навык нельзя редактировать.")
	}
	if input.ExpectedVersion != skill.Version {
		return SkillOperationResult{}, practiceError("version_conflict", "Навык был изменён. Обновите данные и повторите действие.")
	}
	status := strings.TrimSpace(input.Status)
	if status != SkillCatalogActive && status != SkillCatalogInactive {
		return SkillOperationResult{}, practiceError("validation_error", "Статус навыка должен быть active или inactive.")
	}
	criteria, evidence, err := validateSkillFields(input.Title, input.Description, input.Category, input.Level, input.Criteria, input.EvidenceTypes, input.ValidityDays, input.Position, input.Reason)
	if err != nil {
		return SkillOperationResult{}, err
	}
	before := skill
	skill.Title = strings.TrimSpace(input.Title)
	skill.Description = strings.TrimSpace(input.Description)
	skill.Category = strings.TrimSpace(input.Category)
	skill.Level = strings.TrimSpace(input.Level)
	skill.Criteria = criteria
	skill.EvidenceTypes = evidence
	skill.ValidityDays = input.ValidityDays
	skill.Position = input.Position
	skill.Status = status
	if reflect.DeepEqual(before, skill) {
		return SkillOperationResult{}, practiceError("validation_error", "В навыке нет изменений для сохранения.")
	}
	skill.Version++
	skill.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.skills[id] = skill
	result := SkillOperationResult{OperationID: fmt.Sprintf("skill-update-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: skill.Version}
	store.appendSkillAudit(result, "skill_updated", actor, before, skill, input.Reason, now)
	return result, nil
}

func (store *SkillStore) ArchiveSkill(id string, input SkillArchiveInput, actor ReviewActor, now time.Time) (SkillOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateSkillActor(actor); err != nil {
		return SkillOperationResult{}, err
	}
	skill, exists := store.skills[id]
	if !exists {
		return SkillOperationResult{}, practiceError("not_found", fmt.Sprintf("skill %q not found", id))
	}
	if input.ExpectedVersion != skill.Version {
		return SkillOperationResult{}, practiceError("version_conflict", "Навык был изменён. Обновите данные и повторите действие.")
	}
	reason := strings.TrimSpace(input.Reason)
	if utf8.RuneCountInString(reason) < minimumReasonLength {
		return SkillOperationResult{}, practiceError("validation_error", "Укажите основание архивирования не короче 10 символов.")
	}
	if store.skillInUse(skill.ID) {
		return SkillOperationResult{}, practiceError("skill_in_use", "Навык связан с комплектом или карточкой сотрудника и не может быть архивирован.")
	}
	if skill.Status == SkillCatalogArchived {
		return SkillOperationResult{}, practiceError("version_conflict", "Навык уже находится в архиве.")
	}
	before := skill
	skill.Status = SkillCatalogArchived
	skill.Version++
	skill.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.skills[id] = skill
	result := SkillOperationResult{OperationID: fmt.Sprintf("skill-archive-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: skill.Version, Archived: true}
	store.appendSkillAudit(result, "skill_archived", actor, before, skill, reason, now)
	return result, nil
}

func validateSkillActor(actor ReviewActor) error {
	if actor.ID == "" || actor.Role == "" {
		return practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return practiceError("forbidden", "Управлять справочником навыков может только HR.")
	}
	return nil
}

func validateSkillFields(title, description, category, level string, criteria, evidence []string, validityDays, position int, reason string) ([]string, []string, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	category = strings.TrimSpace(category)
	level = strings.TrimSpace(level)
	reason = strings.TrimSpace(reason)
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return nil, nil, practiceError("validation_error", "Название навыка обязательно и не должно превышать 200 символов.")
	}
	if utf8.RuneCountInString(description) > 2000 {
		return nil, nil, practiceError("validation_error", "Описание навыка не должно превышать 2000 символов.")
	}
	if !skillCategories[category] || !skillLevels[level] {
		return nil, nil, practiceError("validation_error", "Проверьте категорию и уровень навыка.")
	}
	if position < 1 || position > 1000 || validityDays < 0 || validityDays > 3650 {
		return nil, nil, practiceError("validation_error", "Позиция должна быть 1–1000, срок действия — 0–3650 дней.")
	}
	normalizedCriteria := normalizeSkillList(criteria)
	if len(normalizedCriteria) < 1 || len(normalizedCriteria) > 20 {
		return nil, nil, practiceError("validation_error", "Укажите от 1 до 20 критериев навыка.")
	}
	for _, criterion := range normalizedCriteria {
		if utf8.RuneCountInString(criterion) > 300 {
			return nil, nil, practiceError("validation_error", "Критерий навыка не должен превышать 300 символов.")
		}
	}
	normalizedEvidence := normalizeSkillList(evidence)
	if len(normalizedEvidence) < 1 || len(normalizedEvidence) > 5 {
		return nil, nil, practiceError("validation_error", "Укажите от 1 до 5 допустимых типов доказательства.")
	}
	for _, item := range normalizedEvidence {
		if !skillEvidenceTypes[item] {
			return nil, nil, practiceError("validation_error", "Недопустимый тип доказательства навыка.")
		}
	}
	if utf8.RuneCountInString(reason) < minimumReasonLength || utf8.RuneCountInString(reason) > 1000 {
		return nil, nil, practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	return normalizedCriteria, normalizedEvidence, nil
}

func normalizeSkillList(items []string) []string {
	seen := make(map[string]bool, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		key := strings.ToLower(item)
		if item == "" || seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, item)
	}
	return result
}

func (store *SkillStore) skillInUse(skillID string) bool {
	for _, kit := range store.kits {
		if kit.Status == "archived" {
			continue
		}
		for _, linkedID := range kit.SkillIDs {
			if linkedID == skillID {
				return true
			}
		}
	}
	if store.employees == nil {
		return false
	}
	items, err := store.employees.List(EmployeeFilter{Scope: "all"})
	if err != nil {
		return false
	}
	for _, raw := range items {
		var document struct {
			Skills []struct {
				ID string `json:"id"`
			} `json:"skills"`
		}
		if json.Unmarshal(raw, &document) != nil {
			continue
		}
		for _, item := range document.Skills {
			if item.ID == skillID {
				return true
			}
		}
	}
	return false
}

func (store *SkillStore) appendSkillAudit(result SkillOperationResult, action string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-skill", OperationID: result.OperationID,
		EntityType: "skill", EntityID: result.EntityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
	})
}
