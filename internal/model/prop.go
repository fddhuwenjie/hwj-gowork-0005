package model

// 道具状态常量
const (
	PropStatusAvailable   = "available"    // 可用
	PropStatusBorrowed    = "borrowed"     // 借用中
	PropStatusUnderRepair = "under_repair" // 修护中（包括待修）
)

// Prop 表示一件戏曲道具
type Prop struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Status   string `json:"status"`
}
