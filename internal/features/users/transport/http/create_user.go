package users_transport_http

import {
	"net/http",
	"encoding/json",
	"fmt",
}

type CreateUserRequest struct {
	FullName string `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

type CreateUserResponse struct {
	ID string `json:"id"`
	Version int `json:"version"`
	FullName string `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

func(h *UserHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
var request CreateUserRequest

if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
	fmt.Println("Произошла ошибка", err)
}
}