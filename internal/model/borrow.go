package model

import "time"

// 借用记录状态常量
const (
	BorrowStatusActive   = "active"   // 借用中
	BorrowStatusReturned = "returned" // 已归还
)

// BorrowRecord 表示一次演出借用记录
type BorrowRecord struct {
	ID         string     `json:"id"`
	PropID     string     `json:"prop_id"`
	Borrower   string     `json:"borrower"`
	BorrowTime time.Time  `json:"borrow_time"`
	ReturnTime *time.Time `json:"return_time,omitempty"`
	Damaged    bool       `json:"damaged"`
	Status     string     `json:"status"`
}
