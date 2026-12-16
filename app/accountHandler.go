package app

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking/service"
)

type AccountHandler struct {
	service service.Account
}

/*
**
http://localhost:8000/customers/2001/account HTTP POST With a body JSON

	{
	    "account_type": "saving",
	    "amount": 5000
	}

notice the body JSON has not account_id field this is because account id is part of the  url

	**
*/
func (h *AccountHandler) NewAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	customerId := vars["customer_id"]

	var request dto.NewAccountRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, err.Error())
	} else {
		request.CustomerId = customerId
		account, appError := h.service.NewAccount(request)
		if appError != nil {
			writeResponse(w, appError.Code, appError.Message)
		} else {
			writeResponse(w, http.StatusCreated, account)
		}
	}

}
