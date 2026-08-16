package service

import (
	"testing"

	"opera-prop-repair/internal/model"
	"opera-prop-repair/internal/store"
)

func setupService() *Service {
	memStore := store.NewMemoryStore()
	return NewService(memStore)
}

func TestBorrowAndRepairMutex(t *testing.T) {
	svc := setupService()
	prop, err := svc.RegisterProp("青龙偃月刀", "刀枪")
	if err != nil {
		t.Fatalf("注册道具失败: %v", err)
	}

	// 借用道具
	borrow, err := svc.BorrowProp(prop.ID, "张三")
	if err != nil {
		t.Fatalf("借用失败: %v", err)
	}
	if borrow.Status != model.BorrowStatusActive {
		t.Fatalf("借用状态应为 active, 实为 %s", borrow.Status)
	}

	// 借用期间尝试送修应失败
	_, err = svc.CreateRepairOrder(prop.ID, "测试")
	if err != ErrPropHasActiveBorrow {
		t.Fatalf("期望错误 ErrPropHasActiveBorrow, 实得 %v", err)
	}

	// 归还（未损坏）
	_, _, err = svc.ReturnProp(borrow.ID, false)
	if err != nil {
		t.Fatalf("归还失败: %v", err)
	}

	// 归还后送修成功
	order, err := svc.CreateRepairOrder(prop.ID, "正常送修")
	if err != nil {
		t.Fatalf("创建修护工单失败: %v", err)
	}
	if order.Status != model.RepairStatusPending {
		t.Fatalf("工单初始状态应为 pending, 实为 %s", order.Status)
	}

	// 存在未完成工单时不能再次借用
	_, err = svc.BorrowProp(prop.ID, "李四")
	if err != ErrPropHasActiveRepair {
		t.Fatalf("期望错误 ErrPropHasActiveRepair, 实得 %v", err)
	}
}

func TestReturnWithDamageCreatesRepair(t *testing.T) {
	svc := setupService()
	prop, err := svc.RegisterProp("凤冠", "头面")
	if err != nil {
		t.Fatalf("注册道具失败: %v", err)
	}
	borrow, err := svc.BorrowProp(prop.ID, "王五")
	if err != nil {
		t.Fatalf("借用失败: %v", err)
	}

	// 有损归还
	_, order, err := svc.ReturnProp(borrow.ID, true)
	if err != nil {
		t.Fatalf("归还失败: %v", err)
	}
	if order == nil {
		t.Fatal("有损归还应自动创建修护工单")
	}
	if order.Status != model.RepairStatusPending {
		t.Fatalf("自动创建工单状态应为 pending, 实为 %s", order.Status)
	}

	// 检查道具状态
	p, err := svc.store.GetProp(prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != model.PropStatusUnderRepair {
		t.Fatalf("道具状态应为 under_repair, 实为 %s", p.Status)
	}
}

func TestRepeatedOperations(t *testing.T) {
	svc := setupService()
	prop, _ := svc.RegisterProp("马鞭", "鞭")
	borrow, _ := svc.BorrowProp(prop.ID, "赵六")

	// 重复归还
	_, _, err := svc.ReturnProp(borrow.ID, false)
	if err != nil {
		t.Fatalf("第一次归还失败: %v", err)
	}
	_, _, err = svc.ReturnProp(borrow.ID, false)
	if err != ErrBorrowAlreadyReturned {
		t.Fatalf("重复归还应返回 ErrBorrowAlreadyReturned, 实得 %v", err)
	}

	// 工单非法流转：直接 pending -> completed
	order, err := svc.CreateRepairOrder(prop.ID, "测试")
	if err != nil {
		t.Fatalf("创建工单失败: %v", err)
	}
	_, err = svc.UpdateRepairOrderStatus(order.ID, model.RepairStatusCompleted)
	if err != ErrInvalidRepairTransition {
		t.Fatalf("pending -> completed 应返回 ErrInvalidRepairTransition, 实得 %v", err)
	}

	// 正确流转 pending -> in_progress -> completed
	_, err = svc.UpdateRepairOrderStatus(order.ID, model.RepairStatusInProgress)
	if err != nil {
		t.Fatalf("pending -> in_progress 失败: %v", err)
	}
	_, err = svc.UpdateRepairOrderStatus(order.ID, model.RepairStatusCompleted)
	if err != nil {
		t.Fatalf("in_progress -> completed 失败: %v", err)
	}

	// 工单完成后道具应可用
	p, _ := svc.store.GetProp(prop.ID)
	if p.Status != model.PropStatusAvailable {
		t.Fatalf("工单完成后道具状态应为 available, 实为 %s", p.Status)
	}

	// 已完成工单再更新应失败
	_, err = svc.UpdateRepairOrderStatus(order.ID, model.RepairStatusInProgress)
	if err != ErrInvalidRepairTransition {
		t.Fatalf("已完成工单再更新应返回 ErrInvalidRepairTransition, 实得 %v", err)
	}
}

func TestGetUnavailablePropsIncludesRepairingProps(t *testing.T) {
	svc := setupService()
	borrowed, _ := svc.RegisterProp("马鞭", "手持")
	repairing, _ := svc.RegisterProp("靠旗", "服饰")
	if _, err := svc.BorrowProp(borrowed.ID, "演员甲"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateRepairOrder(repairing.ID, "旗杆开裂"); err != nil {
		t.Fatal(err)
	}

	props, err := svc.GetUnavailableProps()
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool, len(props))
	for _, prop := range props {
		seen[prop.ID] = true
	}
	if !seen[borrowed.ID] || !seen[repairing.ID] {
		t.Fatalf("不可用清单缺少借用中或修护中道具: %+v", props)
	}
}
