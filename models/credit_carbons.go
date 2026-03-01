package models

import "time"

type CreditCarbon struct {
	ID       int     `json:"id"`
	ForestID int     `json:"forest_id"`
	Quantity float64 `json:"quantity"`
	Status   string  `json:"status"`
	TagPrice float64 `json:"tag_price"`

	TxHash      string `json:"tx_hash"`
	TokenID     string `json:"token_id"`
	OwnerWallet string `json:"owner_wallet"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
