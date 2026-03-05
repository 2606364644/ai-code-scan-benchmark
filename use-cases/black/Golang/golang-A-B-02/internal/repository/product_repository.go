package repository

import (
	"database/sql"
	"fmt"
	"ecommerceproduct02/internal/model"
)

type ProductRepository struct { db *sql.DB }

func NewProductRepository(db *sql.DB) *ProductRepository { return &ProductRepository{db: db} }

func (r *ProductRepository) FindBySort(sortField string) ([]model.Product, error) {
	query := "SELECT id, name, price, stock, category_id, status, created_at FROM products ORDER BY " + sortField
	rows, err := r.db.Query(query)
	if err != nil { return nil, fmt.Errorf("sort query failed: %v", err) }
	defer rows.Close()
	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CategoryID, &p.Status, &p.CreatedAt); err != nil { continue }
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) SearchByKeyword(keyword string) ([]model.Product, error) {
	rows, err := r.db.Query("SELECT id, name, price, stock, category_id, status, created_at FROM products WHERE name LIKE ? OR status = ?", "%"+keyword+"%", keyword)
	if err != nil { return nil, err }
	defer rows.Close()
	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CategoryID, &p.Status, &p.CreatedAt); err != nil { continue }
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) FindByCategory(categoryID int64) ([]model.Product, error) {
	rows, err := r.db.Query("SELECT id, name, price, stock, category_id, status, created_at FROM products WHERE category_id = ?", categoryID)
	if err != nil { return nil, err }
	defer rows.Close()
	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CategoryID, &p.Status, &p.CreatedAt); err != nil { continue }
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) Create(req *model.ProductCreateRequest) (int64, error) {
	result, err := r.db.Exec("INSERT INTO products (name, price, stock, category_id, status) VALUES (?, ?, ?, ?, 'active')", req.Name, req.Price, req.Stock, req.CategoryID)
	if err != nil { return 0, err }
	return result.LastInsertId()
}
