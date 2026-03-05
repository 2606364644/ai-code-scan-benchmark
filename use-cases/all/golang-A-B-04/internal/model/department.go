package model

import "time"

type Department struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	ManagerID int64     `json:"manager_id"`
	CreatedAt time.Time `json:"created_at"`
}
