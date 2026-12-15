package db

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

type Product struct {
	ProductID     int    `json:"productId"`
	Shop          string `json:"shop"`
	Name          string `json:"name"`
	Category      string `json:"category"`
	Subcategory   string `json:"subcategory"`
	Active        bool   `json:"active"`
	State         string `json:"state"`
	AlertQuantity int    `json:"alert_quantity"`
}

func FetchAllActiveProducts(limit, offset int) ([]Product, error) {
	dbCon, err := ConnectToDb()
	if err != nil {
		return nil, err
	}
	defer dbCon.Close()

	query := `
        SELECT shop, productId, name, category, subcategory, alert_quantity
        FROM products
        WHERE active = TRUE
        LIMIT ? OFFSET ?`

	rows, err := dbCon.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.Shop, &p.ProductID, &p.Name, &p.Category, &p.Subcategory, &p.AlertQuantity); err != nil {
			slog.Error("product row not read", "error", err)
			continue
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func FetchNewProducts(limit, offset int) ([]Product, error) {
	dbCon, err := ConnectToDb()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	defer dbCon.Close()

	query := `
		SELECT shop, productId, name, category, subcategory, active, state, alert_quantity
		FROM products
		WHERE state = 'new'
		LIMIT ? OFFSET ?`

	rows, err := dbCon.Query(query, limit, offset)
	if err != nil {
		slog.Error("new products query failed", "error", err)
		return nil, err
	}
	defer rows.Close()

	var products []Product

	for rows.Next() {
		var product Product
		if err := rows.Scan(&product.Shop, &product.ProductID, &product.Name, &product.Category, &product.Subcategory, &product.Active, &product.State, &product.AlertQuantity); err != nil {
			slog.Error("product row not read", "error", err)
			return nil, err
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		slog.Error("product rows not read", "error", err)
		return nil, err
	}

	return products, nil
}

func FetchProductByID(db *sql.DB, id int) (Product, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `SELECT shop, productId, name, category, subcategory, alert_quantity FROM products WHERE id = ?`
	var p Product
	err := db.QueryRowContext(ctx, query, id).Scan(&p.Shop, &p.ProductID, &p.Name, &p.Category, &p.Subcategory, &p.AlertQuantity)
	if err != nil {
		return Product{}, err
	}
	return p, nil
}

func InsertProduct(db *sql.DB, product Product) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	insertQuery := `INSERT INTO products (productId, shop, name, category, subcategory, state, alert_quantity) VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := db.ExecContext(ctx, insertQuery, product.ProductID, product.Shop, product.Name, product.Category, product.Subcategory, "new", product.AlertQuantity)
	if err != nil {
		slog.Error("product not inserted", "product_id", product.ProductID, "name", product.Name, "error", err)
		return err
	}

	slog.Info("product inserted", "product_id", product.ProductID, "name", product.Name)
	return nil
}

func UpdateProductState(productID int, state string) error {
	db, err := ConnectToDb()
	if err != nil {
		return err
	}
	defer db.Close()

	updateQuery := `UPDATE products SET state = ? WHERE productId = ?`

	_, err = db.Exec(updateQuery, state, productID)
	if err != nil {
		return err
	}

	return nil
}

func DisableProduct(db *sql.DB, productID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// SQL query to update the product's active status to FALSE
	query := `
    UPDATE products
    SET active = FALSE
    WHERE id = ?`

	// Execute the query with the provided product ID
	_, err := db.ExecContext(ctx, query, productID)
	if err != nil {
		slog.Error("product not disabled", "id", productID, "error", err)
		return err
	}

	slog.Info("product disabled", "id", productID)
	return nil
}

func EnableProduct(db *sql.DB, productID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// SQL query to update the product's active status to True
	query := `
    UPDATE products
    SET active = TRUE
    WHERE id = ?`

	// Execute the query with the provided product ID
	_, err := db.ExecContext(ctx, query, productID)
	if err != nil {
		slog.Error("product not enabled", "id", productID, "error", err)
		return err
	}

	slog.Info("product enabled", "id", productID)
	return nil
}
