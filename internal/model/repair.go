package model

import "time"

// 修护工单状态常量
const (
	RepairStatusPending    = "pending"     // 待处理
	RepairStatusInProgress = "in_progress" // 修护中
	RepairStatusCompleted  = "completed"   // 已完成
)

// RepairOrder 表示一个道具修护工单
type RepairOrder struct {
	ID          string    `json:"id"`
	PropID      string    `json:"prop_id"`
	CreatedTime time.Time `json:"created_time"`
	Status      string    `json:"status"`
	Note        string    `json:"note,omitempty"`
}
