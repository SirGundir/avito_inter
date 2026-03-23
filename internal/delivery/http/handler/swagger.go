package handler

import (
	"net/http"
	"os"
)

// SwaggerUIHandler serves Swagger UI HTML
func SwaggerUIHandler(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Room Booking API - Swagger UI</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui.css">
    <style>
        body { margin: 0; padding: 0; }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            window.ui = SwaggerUIBundle({
                url: "/api.yaml",
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(html)); err != nil {
		http.Error(w, "failed to write response", http.StatusInternalServerError)
	}
}

// SwaggerSpecHandler serves the OpenAPI specification
func SwaggerSpecHandler(w http.ResponseWriter, r *http.Request) {
	specPath := "docs/swagger/swagger.yaml"
	spec, err := os.ReadFile(specPath)
	if err != nil {
		specPath = "api.yaml"
		spec, err = os.ReadFile(specPath)
		if err != nil {
			http.Error(w, "API specification not found", http.StatusNotFound)
			return
		}
	}

	w.Header().Set("Content-Type", "application/x-yaml")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(spec); err != nil {
		http.Error(w, "failed to write response", http.StatusInternalServerError)
	}
}
