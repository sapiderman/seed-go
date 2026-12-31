package handlers

import (
	"fmt"
	"log/slog"
	"net/http"

	"encoding/json"

	"github.com/sapiderman/seed-go/internal/connector"
	"github.com/sapiderman/seed-go/internal/helpers"
)

// ListUsers lists all users
func (h *Handlers) ListUsers(w http.ResponseWriter, r *http.Request) {

	users, err := h.repo.ListAllUsers(r.Context())
	if err != nil {

		w.WriteHeader(http.StatusNotImplemented)
	}

	fmt.Println(users)
	w.WriteHeader(http.StatusOK)

	// w.Write([]byte(users))
}

// ListDevices lists all users
func (h *Handlers) ListDevices(w http.ResponseWriter, r *http.Request) {

	devlist, err := h.repo.ListAllDevices(r.Context())
	if err != nil {

		w.WriteHeader(http.StatusNotImplemented)
	}
	helpers.HTTPResponseBuilder(r.Context(), w, r, http.StatusOK, "List Devices", devlist)
}

// AddDevice adds a device to database
func (h *Handlers) AddDevice(w http.ResponseWriter, r *http.Request) {
	logf := slog.With("module", "handlers", "fn", "AddDevice()")

	newDevice := connector.Device{}
	err := json.NewDecoder(r.Body).Decode(&newDevice)
	if err != nil {
		logf.Error("bad payload", "err", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
}

// AddUser registers new users
func (h *Handlers) AddUser(w http.ResponseWriter, r *http.Request) {
	logf := slog.With("module", "handlers", "fn", "AddUser()")

	newuser := connector.NewUser{}
	err := json.NewDecoder(r.Body).Decode(&newuser)
	if err != nil {
		logf.Error("bad payload", "err", err)
		helpers.HTTPResponseBuilder(r.Context(), w, r, http.StatusBadRequest, "Bad payload", nil)
		return
	}

	err = validateNewUser(&newuser)
	if err != nil {
		logf.Error("validation failed", "err", err)
		helpers.HTTPResponseBuilder(r.Context(), w, r, http.StatusBadRequest, "Missing or wrong parameters", nil)
		return
	}
}
