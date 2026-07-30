package handler

import (
	"io"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"google.golang.org/protobuf/encoding/protojson"

	pb "github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/gen/go/grpc/v1"
	"github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/internal/store"
)

type ProductHandler struct {
	Store *store.Store
}

// CreateProduct handles POST /api/v1/products
// Expected JSON: {"tbtopNote": {"regular": [...], "promo": {...}, "summary": [...]}}
func (h *ProductHandler) CreateProduct(c echo.Context) error {
	// 1. Read the request body
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "failed to read request body"})
	}

	// 2. Unmarshal into the wrapper message
	//    The proto defines: message CreateProductRequest { TbtopNote tbtop_note = 1 [json_name = "tbtopNote"]; }
	var req pb.CreateProductRequest
	if err := protojson.Unmarshal(body, &req); err != nil {
		log.Printf("Failed to unmarshal JSON: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid JSON format: " + err.Error()})
	}

	// 3. Extract the note
	note := req.TbtopNote
	if note == nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "missing tbtopNote field"})
	}

	// 4. Optional validation: ensure at least one of regular, promo, or summary is present
	if len(note.Regular) == 0 && len(note.Summary) == 0 && len(note.Promo.GetFields()) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "note must have regular, promo or summary"})
	}

	// 5. Marshal the validated note to JSON bytes (for storage as JSONB)
	noteBytes, err := protojson.Marshal(note)
	if err != nil {
		log.Printf("Failed to marshal note: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}

	// 6. Store in the database (store expects []byte)
	created, err := h.Store.CreateTransactionOrderProduct(c.Request().Context(), noteBytes)
	if err != nil {
		log.Printf("Database insert failed: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not create product"})
	}

	// 7. Return the created record (includes tbtop_id and the stored JSON)
	return c.JSON(http.StatusCreated, created)
}
