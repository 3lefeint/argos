package service

import (
	"fmt"
	"log/slog"

	"argos/internal/db"
	"argos/internal/fetch"
	"argos/internal/grafana"
)

// ProcessProduct fetches the prices of p and writes them. It returns the number of prices written.
// A product without a Galaxus offer returns an error that wraps fetch.ErrNoGalaxusOffer.
func ProcessProduct(p db.Product) (int, error) {
	state, prices, err := fetch.GraphReq_price(p.ProductID)
	if err != nil {
		return 0, fmt.Errorf("price fetch: %w", err)
	}
	if !state {
		return 0, nil
	}

	written := 0
	for qty, price := range prices {
		if err := db.WritePrice(price, p.Name, p.Category, p.Subcategory, p.Shop, qty); err != nil {
			return written, fmt.Errorf("price write (qty %d): %w", qty, err)
		}
		slog.Debug("price written", "product_id", p.ProductID, "name", p.Name, "qty", qty, "price", price)
		written++
	}
	return written, nil
}

func SetupProductAlert(p db.Product) error {
	if err := grafana.CreatePriceAlert(p.Name, p.Shop, p.AlertQuantity); err != nil {
		return fmt.Errorf("failed to create alert for %s: %w", p.Name, err)
	}
	slog.Info("alert created", "product_id", p.ProductID, "name", p.Name, "alert_quantity", p.AlertQuantity)
	return nil
}
