package handler

import (
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type coefficientListData struct {
	Items []fixture.CoefficientLevel `json:"items"`
	Total int                        `json:"total"`
}

type coefficientListResponse struct {
	Data coefficientListData `json:"data"`
	Meta responseMeta        `json:"meta"`
}

type coefficientResponse struct {
	Data fixture.CoefficientLevel `json:"data"`
	Meta responseMeta             `json:"meta"`
}

type coefficientOperationResponse struct {
	Data fixture.CoefficientOperationResult `json:"data"`
	Meta responseMeta                       `json:"meta"`
}

type CoefficientsHandler struct {
	Store           CoefficientRepository
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *CoefficientsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	items, err := h.Store.ListCoefficientLevels()
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, coefficientListResponse{
		Data: coefficientListData{Items: items, Total: len(items)},
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

type CoefficientHandler struct {
	Store           CoefficientRepository
	Workflow        CoefficientWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *CoefficientHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		item, ok, err := h.Store.GetCoefficientLevel(id)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Коэффициент не найден."})
			return
		}
		writeJSON(w, http.StatusOK, coefficientResponse{Data: item, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPatch:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.CoefficientLabelUpdateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.UpdateCoefficientLabel(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, coefficientOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
