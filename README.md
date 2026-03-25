# URL Shortener

A simple URL shortener application with a Golang backend and a modern JavaScript frontend.

## Features

- Shorten long URLs to compact, shareable links
- Redirect short URLs to their original destinations
- Persistent storage of shortened URLs in a JSON file
- Simple web UI for user interaction

---

## Project Structure

```
go.mod
urls.json
handlers/
  handler.go           # Short URL code generator
pkg/
  api/
    api.go             # API endpoints and URL store logic
    api_test.go        # Basic test for short URL generation
src/
  server/
    main.go            # Gin server setup and routing
UI/
  index.html           # Frontend UI
  assets/
    css/styles.css     # Styles
    js/main.js         # Frontend logic
    js/api/index.js    # API calls to backend
```

---

## Getting Started

### Prerequisites

- Go 1.18+
- Node.js (for frontend serving)

### Backend Setup

1. **Navigate to the project root:**
   ```sh
   cd path/to/url-shortener
   ```
2. **Run the backend server:**
   ```sh
   go run ./src/server
   ```
   The backend will start on `http://localhost:8080`.

### Frontend Setup

1. **Navigate to the UI folder:**
   ```sh
   cd UI
   ```
2. **Serve the frontend (using `serve`):**
   ```sh
   npx serve .
   ```
   The frontend will be available at the URL provided by `serve` (commonly `http://localhost:3000`).

---

## Usage

- Open the frontend in your browser.
- Enter a URL in the input field and click "Shorten".
- A short URL will be generated and displayed. Clicking it will redirect you to the original URL.

---

## API Endpoints

### POST `/shorten`

- **Request Body:**
  ```json
  { "original_url": "https://example.com" }
  ```
- **Response:**
  ```json
  {
    "short_code": "abc123",
    "short_url": "http://localhost:8080/abc123"
  }
  ```

### GET `/:shorturl`

- Redirects to the original URL if the short code exists.
- Returns 404 JSON error if not found.

---

## Technical Details

- **Backend:**
  - Built with [Gin](https://github.com/gin-gonic/gin)
  - CORS enabled for local frontend development
  - Short codes generated using secure random bytes and base64 encoding
  - URL mappings stored in `urls.json` for persistence
- **Frontend:**
  - Vanilla JS with modular API call logic
  - Simple, responsive HTML/CSS UI

---

## Testing

- Basic test for short URL generation in `pkg/api/api_test.go`:
  ```sh
  go test ./pkg/api
  ```

---

## License

MIT

---

## Author

- Kingori David

---

Feel free to contribute or raise issues!
