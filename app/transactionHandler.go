package app

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/vusimn/banking-lib/errs"
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking/service"
)

type TransactionHandler struct {
	service service.Transaction
}

func (h *TransactionHandler) NewTransaction(w http.ResponseWriter, r *http.Request) {
	var request dto.NewTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		appError := errs.NewBadRequestError("Invalid request body")
		writeResponse(w, appError.Code, appError.AsMessage())
		return
	}

	vars := mux.Vars(r)
	response, appError := h.service.NewTransaction(vars["customer_id"], vars["account_id"], request)
	if appError != nil {
		writeResponse(w, appError.Code, appError.AsMessage())
		return
	}

	writeResponse(w, http.StatusCreated, response)
}
