package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/d1zyy/payment-api/internal/model"
)

func (h *PaymentHandler) DeletePayment(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid payment id", http.StatusBadRequest)
		return
	}

	err = h.service.DeletePayment(r.Context(), id)

	if err != nil {
		if errors.Is(err, model.ErrPaymentNotFound) {
			http.Error(w, "payment not found", http.StatusNotFound)
			return
		}

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}
