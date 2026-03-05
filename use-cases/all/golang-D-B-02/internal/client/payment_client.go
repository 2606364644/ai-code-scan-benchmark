package client

import (
	"fmt"
	"sync"
	"time"
)

type PaymentRecord struct {
	ID        string
	OrderID   string
	Amount    float64
	Status    string
	CreatedAt time.Time
}

type PaymentClient struct {
	mu      sync.RWMutex
	records map[string]*PaymentRecord
}

func NewPaymentClient() *PaymentClient {
	return &PaymentClient{
		records: make(map[string]*PaymentRecord),
	}
}

func (p *PaymentClient) CreateRecord(orderID string, amount float64) (*PaymentRecord, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	id := fmt.Sprintf("pay_%d", time.Now().UnixNano())
	rec := &PaymentRecord{
		ID:        id,
		OrderID:   orderID,
		Amount:    amount,
		Status:    "pending",
		CreatedAt: time.Now(),
	}
	p.records[id] = rec
	return rec, nil
}

func (p *PaymentClient) GetRecord(id string) (*PaymentRecord, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	rec, ok := p.records[id]
	if !ok {
		return nil, fmt.Errorf("payment record not found: %s", id)
	}
	return rec, nil
}

func (p *PaymentClient) UpdateStatus(id, status string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	rec, ok := p.records[id]
	if !ok {
		return fmt.Errorf("payment record not found: %s", id)
	}
	rec.Status = status
	return nil
}
