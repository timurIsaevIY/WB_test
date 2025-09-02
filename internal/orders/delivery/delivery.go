package delivery

import (
	"WB_test/internal/cache"
	"WB_test/internal/orders"
	"context"
	"encoding/json"
	"github.com/gorilla/mux"
	"log/slog"
	"net/http"
	"time"
)

type OrdersHandler struct {
	repo   orders.OrderRepo
	logger *slog.Logger
	cache1 *cache.Cache
}

func NewOrdersHandler(repo orders.OrderRepo, logger *slog.Logger, cache1 *cache.Cache) *OrdersHandler {
	return &OrdersHandler{repo, logger, cache1}
}

func (o *OrdersHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	ctx := r.Context()

	idStr, ok := mux.Vars(r)["id"]
	if !ok {
		o.logger.Warn("Missing id parameter")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ctx = context.WithValue(ctx, "id", idStr)

	o.logger.Info("Starting proccesing GetOrderByID", "id", idStr)

	if ans, ok := o.cache1.Get(idStr); ok {
		o.logger.Info("Order from cache", "order_uid", idStr, "duration", time.Since(start))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write(ans)
		if err != nil {
			o.logger.Error("Error writing response: %v", err)
		}
		return
	}
	order, err := o.repo.GetOrderByID(ctx, idStr)
	if err != nil {
		o.logger.Error("Failed to get order", "error", err, "id", idStr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	o.logger.Info("Order from DB", "order_uid", idStr, "duration", time.Since(start))
	data, err := json.Marshal(order)
	if err != nil {
		o.logger.Error("Failed to marshal order", "error", err, "id", idStr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	o.cache1.Set(idStr, data)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(data)
	if err != nil {
		o.logger.Error("Error writing response: %v", err)
	}
	o.logger.Info("Succesfully proccesed GetOrderByID", "order_uid", order.OrderUID)
	return
}
