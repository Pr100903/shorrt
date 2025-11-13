package api

import (
	"encoding/json"
	"net/http"

	"shortner/models" // Adjust 'go-url-shortener' to your module name
	"shortner/utils"
)

// CreateUser handles the creation of a new user
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// 1. Define a struct to hold the incoming request body
	// We don't use models.User directly in case the request has extra fields
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	// 2. Decode the JSON body from the request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// 3. Validate the input
	if req.Username == "" || req.Password == "" {
		respondWithError(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	// 4. Hash the password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// 5. Create the new user model
	user := &models.User{
		Username: req.Username,
		Password: hashedPassword,
	}

	// 6. Save the user to the database
	err = h.Store.CreateUser(user)
	if err != nil {
		// Check for the specific "username already exists" error
		if err.Error() == "username already exists" {
			respondWithError(w, http.StatusConflict, "Username already exists")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to create user")
		}
		return
	}

	// 7. Send a success response
	// We send a 201 Created status but don't send the user object back (for security)
	respondWithJSON(w, http.StatusCreated, map[string]string{"message": "User created successfully"})
}

// --- Helper Functions ---

// respondWithError sends a JSON error message
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

// respondWithJSON writes a JSON response with a given status code
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		// If marshaling fails, send a generic server error
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Failed to marshal JSON response"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}