package load

import (
	"argos/internal/db"
	"argos/internal/logging"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// Product represents a product item.
type Product struct {
	ProductId   int    `json:"productId"`
	Shop        string `json:"shop"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
}

func InsertProducts(products []Product) error {
	db, err := db.ConnectToDb()
	if err != nil {
		slog.Error("MariaDB connection failed", "error", err)
		return err
	}
	// defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO products (productId, shop, name, category, subcategory)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range products {
		_, err = stmt.ExecContext(ctx, p.ProductId, p.Shop, p.Name, p.Category, p.Subcategory)
		if err != nil {
			return err
		}
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func MainLoad() {
	// Read JSON file
	fileName := "products.json"
	// file, err := os.Open(fileName)
	// if err != nil {
	// 	log.Fatalf("Failed to open file: %v", err)
	// }
	// defer file.Close()

	// // Read file content
	// content, err := io.ReadAll(file)
	// if err != nil {
	// 	log.Fatalf("Failed to read file content: %v", err)
	// }

	// // Log file content
	// log.Printf("File content:\n%s", content)

	products, err := ReadProductsFromFile(fileName)
	if err != nil {
		logging.Fatal("products file not read", "file", fileName, "error", err)
	}

	// Insert products into database
	err = InsertProducts(products)
	if err != nil {
		logging.Fatal("products not inserted", "error", err)
	}

	slog.Info("products inserted", "count", len(products))
}

// ReadProductsFromFile reads products from a JSON file.
func ReadProductsFromFile(fileName string) ([]Product, error) {
	var result struct {
		Items []Product `json:"items"`
	}

	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	byteValue, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(byteValue, &result)
	if err != nil {
		return nil, err
	}

	return result.Items, nil
}
