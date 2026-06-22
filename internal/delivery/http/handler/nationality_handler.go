package handler

import (
	"net/http"

	"github.com/Juancesar123/testgolang/internal/usecase"
)

type NationalityHandler struct {
	uc *usecase.NationalityUseCase
}

func NewNationalityHandler(uc *usecase.NationalityUseCase) *NationalityHandler {
	return &NationalityHandler{uc: uc}
}

func (h *NationalityHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.GetAll()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, http.StatusOK, list)
}
