package handler

import (
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"google.golang.org/protobuf/encoding/protojson"

	pb "github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/gen/go/grpc/v1"
	"github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/internal/store"
)

type ProductHandler struct {
	Store *store.Store
}

func (h *ProductHandler) CreateProduct(c echo.Context) error {
	// 1. Read raw body
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	// 2. Parse into map to extract "tbtopNote"
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
	}

	// 3. Extract the inner "tbtopNote"
	noteRaw, ok := raw["tbtopNote"]
	if !ok {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "missing tbtopNote field"})
	}

	// 4. Unmarshal inner bytes into the proto message
	var note pb.TbtopNote
	req := new(pb.TbtopNote)

	if err := protojson.Unmarshal(noteRaw, &note); err != nil {
		log.Printf("Unmarshal error: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tbtopNote content"})
	}

	// 5. Validate
	if len(note.Regular) == 0 && len(note.Summary) == 0 && len(note.Promo.GetFields()) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "note must have regular, promo or summary"})
	}
	log.Printf("Summary", note.Summary)
	// 6. Marshal back to JSON bytes (for storage)
	noteBytes, err := protojson.Marshal(&note)
	if err != nil {
		log.Printf("Marshal error: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}

	// 7. Store in DB
	log.Printf("Note marshal", noteBytes)
	created, err := h.Store.CreateTransactionOrderProduct(c.Request().Context(), noteBytes)
	if err != nil {
		log.Printf("DB error: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not create product"})
	}

	return c.JSON(http.StatusCreated, created)
}

// GetProductSummary - NEW handler for getting product summary by ID
func (h *ProductHandler) GetProductSummary(c echo.Context) error {
	// Get ID from URL parameter
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid product ID. Must be a number.",
		})
	}

	// Fetch summary from database
	summary, err := h.Store.GetProductSummary(c.Request().Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Product with ID " + idParam + " not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch summary: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, summary)
}
