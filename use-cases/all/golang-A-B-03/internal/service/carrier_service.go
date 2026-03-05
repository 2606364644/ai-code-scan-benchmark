package service

import (
	"logisticsbatch03/internal/model"
	"logisticsbatch03/internal/repository"
)

type CarrierService struct { repo *repository.CarrierRepository }

func NewCarrierService(repo *repository.CarrierRepository) *CarrierService { return &CarrierService{repo: repo} }

func (s *CarrierService) ListAll() ([]model.Carrier, error) { return s.repo.ListAll() }
