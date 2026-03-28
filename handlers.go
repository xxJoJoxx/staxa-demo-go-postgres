package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type handler struct {
	db   *pgxpool.Pool
	tmpl *template.Template
}

type flashData struct {
	Type    string // "success" or "error"
	Message string
}

type pageData struct {
	Title    string
	Contact  Contact
	Contacts []Contact
	Flash    *flashData
	Errors   map[string]string
}

func (h *handler) validateContact(name, email string) map[string]string {
	errs := make(map[string]string)
	if strings.TrimSpace(name) == "" {
		errs["name"] = "Name is required"
	}
	if strings.TrimSpace(email) == "" {
		errs["email"] = "Email is required"
	} else if !emailRegex.MatchString(email) {
		errs["email"] = "Please enter a valid email address"
	}
	return errs
}

// HTML Handlers

func (h *handler) listContacts(w http.ResponseWriter, r *http.Request) {
	contacts, err := getAllContacts(r.Context(), h.db)
	if err != nil {
		http.Error(w, "Failed to load contacts", http.StatusInternalServerError)
		return
	}

	var flash *flashData
	if msg := r.URL.Query().Get("msg"); msg != "" {
		flash = &flashData{Type: "success", Message: msg}
	}

	h.tmpl.ExecuteTemplate(w, "list.html", pageData{
		Title:    "Contacts",
		Contacts: contacts,
		Flash:    flash,
	})
}

func (h *handler) newContactForm(w http.ResponseWriter, r *http.Request) {
	h.tmpl.ExecuteTemplate(w, "form.html", pageData{Title: "New Contact", Errors: map[string]string{}})
}

func (h *handler) createContact(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	c := Contact{
		Name:  strings.TrimSpace(r.FormValue("name")),
		Email: strings.TrimSpace(r.FormValue("email")),
		Phone: strings.TrimSpace(r.FormValue("phone")),
		Notes: strings.TrimSpace(r.FormValue("notes")),
	}

	if errs := h.validateContact(c.Name, c.Email); len(errs) > 0 {
		h.tmpl.ExecuteTemplate(w, "form.html", pageData{
			Title:   "New Contact",
			Contact: c,
			Errors:  errs,
		})
		return
	}

	if err := createContact(r.Context(), h.db, &c); err != nil {
		http.Error(w, "Failed to create contact", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/?msg=Contact+created+successfully", http.StatusSeeOther)
}

func (h *handler) viewContact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	c, err := getContact(r.Context(), h.db, id)
	if err != nil {
		http.Error(w, "Contact not found", http.StatusNotFound)
		return
	}

	var flash *flashData
	if msg := r.URL.Query().Get("msg"); msg != "" {
		flash = &flashData{Type: "success", Message: msg}
	}

	h.tmpl.ExecuteTemplate(w, "detail.html", pageData{
		Title:   c.Name,
		Contact: c,
		Flash:   flash,
	})
}

func (h *handler) editContactForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	c, err := getContact(r.Context(), h.db, id)
	if err != nil {
		http.Error(w, "Contact not found", http.StatusNotFound)
		return
	}

	h.tmpl.ExecuteTemplate(w, "form.html", pageData{
		Title:   "Edit Contact",
		Contact: c,
		Errors:  map[string]string{},
	})
}

func (h *handler) updateContact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	r.ParseForm()
	c := Contact{
		ID:    id,
		Name:  strings.TrimSpace(r.FormValue("name")),
		Email: strings.TrimSpace(r.FormValue("email")),
		Phone: strings.TrimSpace(r.FormValue("phone")),
		Notes: strings.TrimSpace(r.FormValue("notes")),
	}

	if errs := h.validateContact(c.Name, c.Email); len(errs) > 0 {
		h.tmpl.ExecuteTemplate(w, "form.html", pageData{
			Title:   "Edit Contact",
			Contact: c,
			Errors:  errs,
		})
		return
	}

	if err := updateContact(r.Context(), h.db, &c); err != nil {
		http.Error(w, "Failed to update contact", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/contacts/%d?msg=Contact+updated+successfully", id), http.StatusSeeOther)
}

func (h *handler) deleteContact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	if err := deleteContact(r.Context(), h.db, id); err != nil {
		http.Error(w, "Failed to delete contact", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/?msg=Contact+deleted+successfully", http.StatusSeeOther)
}

func (h *handler) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := h.db.Ping(r.Context()); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"status": "error", "detail": "database unreachable"})
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// JSON API Handlers

func (h *handler) apiListContacts(w http.ResponseWriter, r *http.Request) {
	contacts, err := getAllContacts(r.Context(), h.db)
	if err != nil {
		jsonError(w, "Failed to load contacts", http.StatusInternalServerError)
		return
	}
	if contacts == nil {
		contacts = []Contact{}
	}
	jsonResponse(w, http.StatusOK, contacts)
}

func (h *handler) apiCreateContact(w http.ResponseWriter, r *http.Request) {
	var c Contact
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		jsonError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	c.Name = strings.TrimSpace(c.Name)
	c.Email = strings.TrimSpace(c.Email)

	if errs := h.validateContact(c.Name, c.Email); len(errs) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"errors": errs})
		return
	}

	if err := createContact(r.Context(), h.db, &c); err != nil {
		jsonError(w, "Failed to create contact", http.StatusInternalServerError)
		return
	}
	jsonResponse(w, http.StatusCreated, c)
}

func (h *handler) apiGetContact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		jsonError(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}
	c, err := getContact(r.Context(), h.db, id)
	if err != nil {
		jsonError(w, "Contact not found", http.StatusNotFound)
		return
	}
	jsonResponse(w, http.StatusOK, c)
}

func (h *handler) apiUpdateContact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		jsonError(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	var c Contact
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		jsonError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	c.ID = id
	c.Name = strings.TrimSpace(c.Name)
	c.Email = strings.TrimSpace(c.Email)

	if errs := h.validateContact(c.Name, c.Email); len(errs) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"errors": errs})
		return
	}

	if err := updateContact(r.Context(), h.db, &c); err != nil {
		jsonError(w, "Failed to update contact", http.StatusInternalServerError)
		return
	}

	updated, _ := getContact(r.Context(), h.db, id)
	jsonResponse(w, http.StatusOK, updated)
}

func (h *handler) apiDeleteContact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		jsonError(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}
	if err := deleteContact(r.Context(), h.db, id); err != nil {
		jsonError(w, "Failed to delete contact", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func jsonResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
