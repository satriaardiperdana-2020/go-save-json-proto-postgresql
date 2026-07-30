package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"google.golang.org/protobuf/encoding/protojson"

	pb "github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/gen/go/grpc/v1"
	"github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/internal/repository/postgresql"
	"github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/internal/store"
)

type ProductHandler struct {
	Store *store.Store
}

type CreateProductRequest struct {
	TbtopNote string `json:"tbtopNote"`
}

func (h *ProductHandler) CreateProduct(c echo.Context) error {
	var req CreateProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if req.TbtopNote == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tbtopNote is required"})
	}

	var note pb.TbtopNote
	if err := protojson.Unmarshal([]byte(req.TbtopNote), &note); err != nil {
		log.Printf("Failed to parse tbtopNote: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tbtopNote JSON"})
	}

	if len(note.Regular) == 0 && len(note.Summary) == 0 && len(note.Promo.GetFields()) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "note must have regular, promo or summary"})
	}

	noteBytes, err := protojson.Marshal(&note)
	if err != nil {
		log.Printf("Failed to marshal note: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}

	params := postgresql.CreateTransactionOrderProductParams{
		TbtopNote: json.RawMessage(noteBytes),
	}

	created, err := h.Store.CreateTransactionOrderProduct(context.Background(), params)
	if err != nil {
		log.Printf("DB insert failed: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not create product"})
	}

	return c.JSON(http.StatusCreated, created)
}
