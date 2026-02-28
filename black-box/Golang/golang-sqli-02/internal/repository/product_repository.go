package repository

import (
	"sqlinjection02/internal/model"

	"gorm.io/gorm"
)

// ProductRepository handles database operations for products using GORM
// SINK POINT: This is where SQL queries are executed
// VULNERABILITY: GORM's Order() method is vulnerable to SQL injection
// Even though GORM uses prepared statements for WHERE conditions, Order() concatenates strings directly
type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

// FindProducts retrieves products with sorting
// SINK POINT - GORM Order() SQL INJECTION
// Even though WHERE uses prepared statements, Order() concatenates directly
func (pr *ProductRepository) FindProducts(sortBy string) ([]model.Product, error) {
	var products []model.Product

	// VULNERABILITY: Order() method concatenates string directly into SQL!
	// Even if we filtered the input in service layer, GORM will execute it as raw SQL
	// GORM generates: SELECT * FROM products ORDER BY <sortBy>
	// If sortBy = "price DESC, IF(1=1,SLEEP(5),0)"
	// The SLEEP() will execute!
	err := pr.db.Order(sortBy).Find(&products).Error

	return products, err
}
