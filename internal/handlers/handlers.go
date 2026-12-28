package handlers

import (
	"encoding/json"
	"learn_go/internal/service"
	"learn_go/internal/structs"
	"net/http"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var user structs.UserAccount

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	createdUser, err := service.CreateUser(user)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	createdUser.Password = ""
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(createdUser)
}
