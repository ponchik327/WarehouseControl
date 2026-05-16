package httptransport

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ponchik327/WarehouseControl/internal/domain"
	"github.com/ponchik327/WarehouseControl/internal/service"
)

type Handler struct {
	auth    service.AuthService
	items   service.ItemService
	history service.HistoryService
}

func NewHandler(auth service.AuthService, items service.ItemService, history service.HistoryService) *Handler {
	return &Handler{auth: auth, items: items, history: history}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		_, _ = w.Write([]byte(`{"error":"encode"}`))
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func mapErr(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "not found"
	case errors.Is(err, domain.ErrInvalidInput):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrInvalidCredential):
		return http.StatusUnauthorized, "invalid credentials"
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, "forbidden"
	case errors.Is(err, domain.ErrConflict):
		return http.StatusConflict, "conflict"
	default:
		return http.StatusInternalServerError, "internal error"
	}
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	token, user, err := h.auth.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		status, msg := mapErr(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, _ := userFromCtx(r.Context())
	writeJSON(w, http.StatusOK, u)
}

func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	u, _ := userFromCtx(r.Context())
	var in domain.ItemInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	item, err := h.items.Create(r.Context(), u, in)
	if err != nil {
		status, msg := mapErr(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.items.List(r.Context())
	if err != nil {
		status, msg := mapErr(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) GetItem(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	it, err := h.items.Get(r.Context(), id)
	if err != nil {
		status, msg := mapErr(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	u, _ := userFromCtx(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in domain.ItemInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	item, err := h.items.Update(r.Context(), u, id, in)
	if err != nil {
		status, msg := mapErr(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	u, _ := userFromCtx(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.items.Delete(r.Context(), u, id); err != nil {
		status, msg := mapErr(err)
		writeError(w, status, msg)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseHistoryFilter(r *http.Request) (domain.HistoryFilter, error) {
	q := r.URL.Query()
	f := domain.HistoryFilter{}
	if v := q.Get("item_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return f, errors.New("invalid item_id")
		}
		f.ItemID = &id
	}
	if v := q.Get("actor_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return f, errors.New("invalid actor_id")
		}
		f.ActorID = &id
	}
	if v := q.Get("action"); v != "" {
		a := domain.HistoryAction(v)
		f.Action = &a
	}
	if v := q.Get("from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return f, errors.New("invalid from")
		}
		f.From = &t
	}
	if v := q.Get("to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return f, errors.New("invalid to")
		}
		f.To = &t
	}
	if v := q.Get("limit"); v != "" {
		n, _ := strconv.Atoi(v)
		f.Limit = n
	}
	if v := q.Get("offset"); v != "" {
		n, _ := strconv.Atoi(v)
		f.Offset = n
	}
	return f, nil
}

func (h *Handler) ListHistory(w http.ResponseWriter, r *http.Request) {
	f, err := parseHistoryFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	entries, err := h.history.List(r.Context(), f)
	if err != nil {
		status, msg := mapErr(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func (h *Handler) ExportHistoryCSV(w http.ResponseWriter, r *http.Request) {
	f, err := parseHistoryFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	f.Limit = 1000
	entries, err := h.history.List(r.Context(), f)
	if err != nil {
		status, msg := mapErr(err)
		writeError(w, status, msg)
		return
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="history.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "item_id", "action", "actor_id", "actor_name", "changes", "created_at"})
	for _, e := range entries {
		actorID := ""
		if e.ActorID != nil {
			actorID = e.ActorID.String()
		}
		actorName := ""
		if e.ActorName != nil {
			actorName = *e.ActorName
		}
		changesJSON, err := json.Marshal(e.Changes)
		if err != nil {
			changesJSON = []byte("{}")
		}
		_ = cw.Write([]string{
			strconv.FormatInt(e.ID, 10),
			e.ItemID.String(),
			string(e.Action),
			actorID,
			actorName,
			string(changesJSON),
			e.CreatedAt.Format(time.RFC3339),
		})
	}
	cw.Flush()
}
