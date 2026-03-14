package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abrahamcalf/apizipcodes/internal/store"
)

const (
	defaultLimit = 20
	maxLimit     = 200
)

// Handler holds dependencies for all HTTP handlers.
type Handler struct {
	store *store.Store
}

func New(s *store.Store) *Handler {
	return &Handler{store: s}
}

// --- Response helpers ---

type Meta struct {
	Total  int `json:"total"`
	Limit  int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
}

type envelope struct {
	Data any   `json:"data"`
	Meta *Meta `json:"meta,omitempty"`
}

type apiError struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, apiError{Error: errorBody{Code: code, Message: msg}})
}

func parsePagination(r *http.Request) (limit, offset int) {
	limit = defaultLimit
	offset = 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	return
}

// --- Handlers ---

// Health godoc
// GET /health
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	st := h.store.GetStats()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"total_registros": st.TotalRecords,
		"cargado_en":     st.LoadedAt.Format(time.RFC3339),
	})
}

// Stats godoc
// GET /v1/stats
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{Data: h.store.GetStats()})
}

// GetByZip godoc
// GET /v1/zip/{codigo}
func (h *Handler) GetByZip(w http.ResponseWriter, r *http.Request) {
	cp := chi.URLParam(r, "codigo")
	cp = strings.TrimSpace(cp)
	if len(cp) != 5 {
		writeError(w, http.StatusBadRequest, "INVALID_ZIP", "El código postal debe tener 5 dígitos")
		return
	}

	results, ok := h.store.GetByZip(cp)
	if !ok || len(results) == 0 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Código postal no encontrado")
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		Data: results,
		Meta: &Meta{Total: len(results)},
	})
}

// ListStates godoc
// GET /v1/states
func (h *Handler) ListStates(w http.ResponseWriter, r *http.Request) {
	states := h.store.ListStates()
	writeJSON(w, http.StatusOK, envelope{
		Data: states,
		Meta: &Meta{Total: len(states)},
	})
}

// ListMunicipalities godoc
// GET /v1/municipalities?estado=X
func (h *Handler) ListMunicipalities(w http.ResponseWriter, r *http.Request) {
	estado := r.URL.Query().Get("estado")
	if estado == "" {
		writeError(w, http.StatusBadRequest, "MISSING_PARAM", "Se requiere el parámetro 'estado'")
		return
	}

	munis, ok := h.store.ListMunicipalities(estado)
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Estado no encontrado")
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		Data: munis,
		Meta: &Meta{Total: len(munis)},
	})
}

// ListCities godoc
// GET /v1/cities?estado=X
func (h *Handler) ListCities(w http.ResponseWriter, r *http.Request) {
	estado := r.URL.Query().Get("estado")
	if estado == "" {
		writeError(w, http.StatusBadRequest, "MISSING_PARAM", "Se requiere el parámetro 'estado'")
		return
	}

	cities, ok := h.store.ListCities(estado)
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Estado no encontrado")
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		Data: cities,
		Meta: &Meta{Total: len(cities)},
	})
}

// GetByState godoc
// GET /v1/state/{estado}?limit=N&offset=N
func (h *Handler) GetByState(w http.ResponseWriter, r *http.Request) {
	estado := chi.URLParam(r, "estado")
	limit, offset := parsePagination(r)

	results, ok := h.store.GetByState(estado)
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Estado no encontrado")
		return
	}

	total := len(results)
	end := offset + limit
	if offset >= total {
		results = nil
	} else {
		if end > total {
			end = total
		}
		results = results[offset:end]
	}

	writeJSON(w, http.StatusOK, envelope{
		Data: results,
		Meta: &Meta{Total: total, Limit: limit, Offset: offset},
	})
}

// GetByMunicipality godoc
// GET /v1/municipality?estado=X&municipio=Y&limit=N&offset=N
func (h *Handler) GetByMunicipality(w http.ResponseWriter, r *http.Request) {
	estado := r.URL.Query().Get("estado")
	municipio := r.URL.Query().Get("municipio")
	if estado == "" || municipio == "" {
		writeError(w, http.StatusBadRequest, "MISSING_PARAM", "Se requieren los parámetros 'estado' y 'municipio'")
		return
	}

	limit, offset := parsePagination(r)
	results, ok := h.store.GetByMunicipality(estado, municipio)
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Municipio no encontrado")
		return
	}

	total := len(results)
	end := offset + limit
	if offset >= total {
		results = nil
	} else {
		if end > total {
			end = total
		}
		results = results[offset:end]
	}

	writeJSON(w, http.StatusOK, envelope{
		Data: results,
		Meta: &Meta{Total: total, Limit: limit, Offset: offset},
	})
}

// GetByCity godoc
// GET /v1/city?estado=X&ciudad=Y&limit=N&offset=N
func (h *Handler) GetByCity(w http.ResponseWriter, r *http.Request) {
	estado := r.URL.Query().Get("estado")
	ciudad := r.URL.Query().Get("ciudad")
	if estado == "" || ciudad == "" {
		writeError(w, http.StatusBadRequest, "MISSING_PARAM", "Se requieren los parámetros 'estado' y 'ciudad'")
		return
	}

	limit, offset := parsePagination(r)
	results, ok := h.store.GetByCity(estado, ciudad)
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Ciudad no encontrada")
		return
	}

	total := len(results)
	end := offset + limit
	if offset >= total {
		results = nil
	} else {
		if end > total {
			end = total
		}
		results = results[offset:end]
	}

	writeJSON(w, http.StatusOK, envelope{
		Data: results,
		Meta: &Meta{Total: total, Limit: limit, Offset: offset},
	})
}

// Search godoc
// GET /v1/search?q=X&estado=X&municipio=X&tipo=X&zona=X&limit=N&offset=N
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := parsePagination(r)

	filter := store.SearchFilter{
		Query:     q.Get("q"),
		Estado:    q.Get("estado"),
		Municipio: q.Get("municipio"),
		Tipo:      q.Get("tipo"),
		Zona:      q.Get("zona"),
	}

	if filter.Query == "" && filter.Estado == "" && filter.Municipio == "" &&
		filter.Tipo == "" && filter.Zona == "" {
		writeError(w, http.StatusBadRequest, "MISSING_PARAM",
			"Se requiere al menos un parámetro de búsqueda: q, estado, municipio, tipo o zona")
		return
	}

	results, total := h.store.Search(filter, limit, offset)

	writeJSON(w, http.StatusOK, envelope{
		Data: results,
		Meta: &Meta{Total: total, Limit: limit, Offset: offset},
	})
}

// Reload godoc
// POST /v1/admin/reload
// Body (opcional): {"ruta": "/ruta/al/CPdescarga.xml"}
// Si no se envía body, recarga desde la ruta configurada actualmente.
func (h *Handler) Reload(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Ruta string `json:"ruta"`
	}

	// Best-effort decode; empty body is fine
	_ = json.NewDecoder(r.Body).Decode(&body)

	path := body.Ruta
	if path == "" {
		path = h.store.GetStats().DataPath
	}
	if path == "" {
		writeError(w, http.StatusBadRequest, "MISSING_PARAM",
			"Especifica la ruta del archivo en el campo 'ruta'")
		return
	}

	if err := h.store.LoadFromFile(path); err != nil {
		writeError(w, http.StatusInternalServerError, "RELOAD_FAILED", err.Error())
		return
	}

	st := h.store.GetStats()
	writeJSON(w, http.StatusOK, envelope{Data: st})
}
