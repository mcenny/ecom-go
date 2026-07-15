package products

import (
	"log"
	"net/http"

	"github.com/mcenny/ecom-api/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProduct(w http.ResponseWriter, r *http.Request) {
	// 1. Call the service -> ListProduct
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// 2. Return JSON in an HTTP response
	json.Write(w, http.StatusOK, products)
}

// func (h *handler) GetProductById(w http.ResponseWriter, r *http.Request){
// 	product, err := h.service.GetProductById()
// }
