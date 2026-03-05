package service

import (
	"fmt"
	"ecommerceproduct02/internal/model"
	"ecommerceproduct02/internal/repository"
	"ecommerceproduct02/internal/util"
)

type sortHandlerFunc func(req *model.ProductSortRequest) ([]model.Product, error)

type ProductService struct {
	repo        *repository.ProductRepository
	opHandlers  map[string]sortHandlerFunc
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	s := &ProductService{repo: repo}
	s.opHandlers = map[string]sortHandlerFunc{
		"sort":     s.handleSort,
		"keyword":  s.handleKeyword,
		"category": s.handleCategory,
	}
	return s
}

func (s *ProductService) Query(req *model.ProductSortRequest) (*model.ProductResponse, error) {
	handler, ok := s.opHandlers[req.OpType]
	if !ok { return &model.ProductResponse{Success: false, Error: fmt.Sprintf("unknown op_type: %s", req.OpType)}, nil }
	products, err := handler(req)
	if err != nil { return &model.ProductResponse{Success: false, Error: err.Error()}, nil }
	return &model.ProductResponse{Success: true, Data: products, Total: len(products)}, nil
}

func (s *ProductService) handleSort(req *model.ProductSortRequest) ([]model.Product, error) {
	if req.SortField == "" { req.SortField = "price" }

	if !util.ValidateSortFieldPrefix(req.SortField) {
		return nil, fmt.Errorf("invalid sort field: %s", req.SortField)
	}
	return s.repo.FindBySort(req.SortField)
}

func (s *ProductService) handleKeyword(req *model.ProductSortRequest) ([]model.Product, error) {
	if !util.ValidateKeyword(req.Keyword) { return nil, fmt.Errorf("keyword required") }
	return s.repo.SearchByKeyword(req.Keyword)
}

func (s *ProductService) handleCategory(req *model.ProductSortRequest) ([]model.Product, error) {
	return s.repo.FindByCategory(0)
}

func (s *ProductService) Create(req *model.ProductCreateRequest) (int64, error) {
	return s.repo.Create(req)
}
