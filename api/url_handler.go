package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"log"

	"github.com/go-chi/chi/v5"
	"shortner/models" // Adjust 'go-url-shortener' to your module name
	"shortner/store"
	"shortner/utils"
)

func (h *Handler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	// 1. Define a struct for the request body
	var req struct {
		LongURL  string `json:"long_url"`
		Username string `json:"username"`
		Password string `json:"password"`
	}

	// 2. Decode the request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// 3. Validate input
	if req.LongURL == "" || req.Username == "" || req.Password == "" {
		respondWithError(w, http.StatusBadRequest, "long_url, username, and password are required")
		return
	}

	// 4. Authenticate the user
	user, err := h.Store.GetUserByUsername(req.Username)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "User not found")
		return
	}

	// 5. Check the password
	if !utils.CheckPasswordHash(req.Password, user.Password) {
		respondWithError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// 6. Generate the short code
	shortCode := utils.GenerateShortCode(req.LongURL, req.Username)

	// 7. Create the URL model
	newURL := &models.URL{
		LongURL:   req.LongURL,
		ShortCode: shortCode,
		Username:  req.Username,
	}

	// 8. Save the URL to the database
	err = h.Store.SaveURL(newURL)
	if err != nil {
		// Handle the specific collision error
		if errors.Is(err, store.ErrCollision) {
			respondWithError(w, http.StatusConflict, "A collision occurred. Try modifying the long URL slightly.")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to save URL")
		}
		return
	}

	// 9. Respond with the new short URL
	// We'll assume your app is running at the root.
	// A production app would read this domain from the .env file.
	response := map[string]string{
		"short_url": "/" + shortCode,
	}
	respondWithJSON(w, http.StatusCreated, response)
}

// Redirect handles redirecting the short code to the long URL
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	// 1. Get the short code from the URL path parameter
	shortCode := chi.URLParam(r, "shortCode")
	log.Printf("Attempting to redirect code: '%s'", shortCode)
	if shortCode == "" {
		respondWithError(w, http.StatusBadRequest, "Short code is required")
		return
	}

	// 2. Get the long URL from the store
	longURL, err := h.Store.GetLongURL(shortCode)
	if err != nil {
		// Check for the specific "not found" error
		if errors.Is(err, store.ErrURLNotFound) {
			respondWithError(w, http.StatusNotFound, "Short URL not found")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Database error")
		}
		return
	}

	// 3. Issue the HTTP Redirect
	// http.StatusFound (302) tells the browser to go to the new location
	http.Redirect(w, r, longURL, http.StatusFound)
}