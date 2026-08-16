package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"opera-prop-repair/internal/service"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/props", h.handleProps)
	mux.HandleFunc("/borrows", h.handleBorrows)
	mux.HandleFunc("/returns", h.handleReturns)
	mux.HandleFunc("/repairs", h.handleRepairs)
	mux.HandleFunc("/props/unavailable", h.handleUnavailable)
}

// 统一响应
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// POST /props
func (h *Handler) handleProps(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req struct {
		Name     string `json:"name"`
		Category string `json:"category"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体解析失败")
		return
	}
	prop, err := h.svc.RegisterProp(req.Name, req.Category)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, prop)
}

// POST /borrows
func (h *Handler) handleBorrows(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req struct {
		PropID   string `json:"prop_id"`
		Borrower string `json:"borrower"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体解析失败")
		return
	}
	record, err := h.svc.BorrowProp(req.PropID, req.Borrower)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, service.ErrPropNotAvailable) || errors.Is(err, service.ErrPropHasActiveBorrow) || errors.Is(err, service.ErrPropHasActiveRepair) {
			status = http.StatusConflict
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, record)
}

// POST /returns
func (h *Handler) handleReturns(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req struct {
		BorrowID string `json:"borrow_id"`
		Damaged  bool   `json:"damaged"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体解析失败")
		return
	}
	record, repairOrder, err := h.svc.ReturnProp(req.BorrowID, req.Damaged)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, service.ErrBorrowAlreadyReturned) {
			status = http.StatusConflict
		}
		writeError(w, status, err.Error())
		return
	}
	resp := map[string]interface{}{"borrow": record}
	if repairOrder != nil {
		resp["repair_order"] = repairOrder
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleRepairs 处理 /repairs 接口：POST 创建工单，PUT 更新工单状态
func (h *Handler) handleRepairs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		// 仅允许路径为 /repairs 或 /repairs/ 的 POST
		if r.URL.Path != "/repairs" && r.URL.Path != "/repairs/" {
			writeError(w, http.StatusNotFound, "接口不存在")
			return
		}
		var req struct {
			PropID string `json:"prop_id"`
			Note   string `json:"note"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "请求体解析失败")
			return
		}
		order, err := h.svc.CreateRepairOrder(req.PropID, req.Note)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, service.ErrPropHasActiveBorrow) || errors.Is(err, service.ErrPropHasActiveRepair) {
				status = http.StatusConflict
			}
			writeError(w, status, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, order)

	case http.MethodPut:
		// 路径 /repairs/{id}
		path := strings.TrimPrefix(r.URL.Path, "/repairs/")
		if path == "" || strings.Contains(path, "/") {
			writeError(w, http.StatusBadRequest, "无效的工单ID")
			return
		}
		var req struct {
			Status string `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "请求体解析失败")
			return
		}
		order, err := h.svc.UpdateRepairOrderStatus(path, req.Status)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, service.ErrInvalidRepairTransition) {
				status = http.StatusConflict
			}
			writeError(w, status, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, order)

	default:
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 或 PUT")
	}
}

// GET /props/unavailable
func (h *Handler) handleUnavailable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET")
		return
	}
	props, err := h.svc.GetUnavailableProps()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"props": props})
}
