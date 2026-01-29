package model

import "time"

 type TansectionType string

 const (
 Deposit TansectionType = "Deposit"
 Payment TansectionType = "Payment"
 )

 type Tansection struct {
 ID int64
 UserID    string
 Type TansectionType
 Amount int64
 TimeStanmp time.Time
 }
