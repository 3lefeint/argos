package cron

import (
	"errors"
	"log/slog"
	"os"
	"time"

	"argos/internal/db"
	"argos/internal/fetch"
	"argos/internal/service"
	"argos/internal/util"

	"github.com/go-co-op/gocron"
)

var (
	CRON_RUN_HOURLY      string
	CRON_RUN_NEW_PRODUCT string
)

// CronManager initializes and starts the cron scheduler.
func CronManager() {
	CRON_RUN_HOURLY = os.Getenv("CRON_RUN_HOURLY")
	CRON_RUN_NEW_PRODUCT = os.Getenv("CRON_RUN_NEW_PRODUCT")
	slog.Info("cron jobs scheduled", "price_fetch", CRON_RUN_HOURLY, "new_products", CRON_RUN_NEW_PRODUCT)

	// Create a new scheduler in UTC time zone
	s := gocron.NewScheduler(time.UTC)

	if _, err := s.Cron(CRON_RUN_HOURLY).Do(RunHourlyJob); err != nil {
		slog.Error("cron job not scheduled", "job", "price_fetch", "schedule", CRON_RUN_HOURLY, "error", err)
	}
	if _, err := s.Cron(CRON_RUN_NEW_PRODUCT).Do(RunNewProductsJob); err != nil {
		slog.Error("cron job not scheduled", "job", "new_products", "schedule", CRON_RUN_NEW_PRODUCT, "error", err)
	}

	// Start the scheduler asynchronously
	s.StartAsync()
}

// runStats counts the outcome of one job run.
type runStats struct {
	products, pricesWritten, skipped, errors int
}

// process fetches and writes the prices of one product and records the outcome.
func (st *runStats) process(p db.Product) bool {
	st.products++
	n, err := service.ProcessProduct(p)
	st.pricesWritten += n
	switch {
	case errors.Is(err, fetch.ErrNoGalaxusOffer):
		st.skipped++
		slog.Debug("product skipped", "product_id", p.ProductID, "name", p.Name, "reason", "no offer sold by Galaxus")
		return false
	case err != nil:
		st.errors++
		slog.Error("product failed", "product_id", p.ProductID, "name", p.Name, "error", err)
		return false
	}
	return true
}

func (st *runStats) log(msg string, start time.Time) {
	slog.Info(msg,
		"products", st.products,
		"prices_written", st.pricesWritten,
		"skipped", st.skipped,
		"errors", st.errors,
		"duration", time.Since(start).Round(time.Millisecond))
}

// RunHourlyJob fetches the prices of all active products.
func RunHourlyJob() {
	limit := 10
	offset := 0
	scrapeDelay := util.GetEnvAsInt("SCRAPE_DELAY_MS", 5000)

	start := time.Now()
	var st runStats

	for {
		products, err := db.FetchAllActiveProducts(limit, offset)
		if err != nil {
			slog.Error("active products not loaded", "error", err)
			return
		}
		if len(products) == 0 {
			break
		}

		for _, product := range products {
			st.process(product)
			time.Sleep(time.Duration(scrapeDelay) * time.Millisecond)
		}
		offset += limit
	}

	st.log("price fetch finished", start)
}

// RunNewProductsJob fetches the first prices of new products, creates their alert rules and marks them known.
// It logs only when there are new products.
func RunNewProductsJob() {
	limit := 10
	offset := 0
	scrapeDelay := util.GetEnvAsInt("SCRAPE_DELAY_MS", 5000)

	start := time.Now()
	var st runStats

	for {
		products, err := db.FetchNewProducts(limit, offset)
		if err != nil {
			slog.Error("new products not loaded", "error", err)
			return
		}
		if len(products) == 0 {
			break
		}

		for _, product := range products {
			if !st.process(product) {
				continue
			}

			if err := service.SetupProductAlert(product); err != nil {
				slog.Error("alert not created", "product_id", product.ProductID, "name", product.Name, "error", err)
			}

			if err := db.UpdateProductState(product.ProductID, "known"); err != nil {
				slog.Error("product state not updated", "product_id", product.ProductID, "name", product.Name, "error", err)
			}

			time.Sleep(time.Duration(scrapeDelay) * time.Millisecond)
		}
		offset += limit
	}

	if st.products > 0 {
		st.log("new products processed", start)
	}
}
