package handler

import (
	"encoding/json"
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
	if err := protojson.Unmarshal(noteRaw, &note); err != nil {
		log.Printf("Unmarshal error: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tbtopNote content"})
	}

	// 5. Validate
	if len(note.Regular) == 0 && len(note.Summary) == 0 && len(note.Promo.GetFields()) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "note must have regular, promo or summary"})
	}

	// 6. Marshal back to JSON bytes (for storage)
	noteBytes, err := protojson.Marshal(&note)
	if err != nil {
		log.Printf("Marshal error: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}

	// 7. Store in DB
	created, err := h.Store.CreateTransactionOrderProduct(c.Request().Context(), noteBytes)
	if err != nil {
		log.Printf("DB error: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not create product"})
	}

	return c.JSON(http.StatusCreated, created)
}
