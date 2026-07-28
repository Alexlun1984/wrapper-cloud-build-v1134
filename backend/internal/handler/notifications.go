package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type notificationListData struct {
	Items []fixture.Notification `json:"items"`
	Total int                    `json:"total"`
}

type notificationListResponse struct {
	Data notificationListData `json:"data"`
	Meta responseMeta         `json:"meta"`
}

type notificationResponse struct {
	Data fixture.Notification `json:"data"`
	Meta responseMeta         `json:"meta"`
}

type NotificationsHandler struct {
	Store           NotificationService
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *NotificationsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	employeeID := actor.ID
	if actor.Role == "hr" || actor.Role == "admin" {
		employeeID = strings.TrimSpace(r.URL.Query().Get("employeeId"))
	}
	if employeeID == "" {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: "Не указан сотрудник-получатель."})
		return
	}
	items, err := h.Store.ListNotifications(employeeID)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, notificationListResponse{Data: notificationListData{Items: items, Total: len(items)}, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

type EmployeeNotificationHandler struct {
	Employees       EmployeeRepository
	Store           NotificationService
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *EmployeeNotificationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	employeeID := r.PathValue("id")
	if _, ok, err := h.Employees.GetEmployee(employeeID); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	} else if !ok {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Сотрудник не найден."})
		return
	}
	var input fixture.NotificationCreateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: "Некорректное тело запроса."})
		return
	}
	item, err := h.Store.CreateNotification(employeeID, input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusCreated, notificationResponse{Data: item, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}
