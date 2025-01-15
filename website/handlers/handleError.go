package handlers

import (
	"log"
	"net/http" // Package for handling HTTP requests and responses
)

// RenderErrorTemplate renders the "errors.html" template with a given status code and error message
func RenderErrorTemplate(w http.ResponseWriter, statusCode int, message string) {
<<<<<<< HEAD
	// Set the status code for the HTTP response
=======
	// Set the status code of the response
>>>>>>> bb37d1316a8d298ee54c9ff3658431d50097a476
	w.WriteHeader(statusCode)

	// Define the data structure to pass to the template
	data := struct {
		StatusCode int
		Message    string
	}{
		StatusCode: statusCode,
		Message:    message,
	}

	// Attempt to render the "errors.html" template with the provided data
	err := Templates.ExecuteTemplate(w, "errors.html", data)
	if err != nil {
		// Log the error
		log.Printf("Error rendering template: %v", err)

		// Write the error response only if the template rendering fails
		if statusCode != http.StatusInternalServerError {
			w.WriteHeader(http.StatusInternalServerError) // Set 500 if the error page cannot be rendered
		}

		// Write a generic error message
		w.Write([]byte("An unexpected error occurred while processing your request."))
		return
	}
<<<<<<< HEAD

=======
>>>>>>> bb37d1316a8d298ee54c9ff3658431d50097a476
}


