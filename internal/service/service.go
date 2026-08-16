package service

import (
	"errors"
	"time"

	"opera-prop-repair/internal/model"
	"opera-prop-repair/internal/store"
)

var (
	ErrPropNotAvailable        = errors.New("道具当前不可用")
	ErrPropHasActiveBorrow     = errors.New("道具存在进行中的借用记录")
	ErrPropHasActiveRepair     = errors.New("道具存在未完成的修护工单")
	ErrBorrowAlreadyReturned   = errors.New("借用记录已归还")
	ErrInvalidRepairTransition = errors.New("非法的修护工单状态流转")
)

// Service 提供业务逻辑
type Service struct {
	store *store.MemoryStore
}

func NewService(s *store.MemoryStore) *Service {
	return &Service{store: s}
}

// RegisterProp 登记新道具
func (s *Service) RegisterProp(name, category string) (*model.Prop, error) {
	if name == "" || category == "" {
		return nil, errors.New("道具名称和分类不能为空")
	}
	return s.store.CreateProp(name, category)
}

// BorrowProp 借用道具
func (s *Service) BorrowProp(propID, borrower string) (*model.BorrowRecord, error) {
	if borrower == "" {
		return nil, errors.New("借用人不能为空")
	}
	prop, err := s.store.GetProp(propID)
	if err != nil {
		return nil, err
	}

	// 先检查是否有未完成修护工单，避免因道具状态为 under_repair 而误返回 ErrPropNotAvailable
	if _, err := s.store.GetActiveRepairOrderByProp(propID); err == nil {
		return nil, ErrPropHasActiveRepair
	}
	// 再检查是否有进行中借用
	if _, err := s.store.GetActiveBorrowByProp(propID); err == nil {
		return nil, ErrPropHasActiveBorrow
	}

	// 最后检查道具状态是否为可用
	if prop.Status != model.PropStatusAvailable {
		return nil, ErrPropNotAvailable
	}

	now := time.Now()
	record := &model.BorrowRecord{
		PropID:     propID,
		Borrower:   borrower,
		BorrowTime: now,
		Status:     model.BorrowStatusActive,
	}
	if err := s.store.CreateBorrowRecord(record); err != nil {
		return nil, err
	}
	// 更新道具状态为借用中
	if err := s.store.UpdatePropStatus(propID, model.PropStatusBorrowed); err != nil {
		return nil, err
	}
	return record, nil
}

// ReturnProp 归还道具，damaged 表示是否损坏
func (s *Service) ReturnProp(borrowID string, damaged bool) (*model.BorrowRecord, *model.RepairOrder, error) {
	record, err := s.store.GetBorrowRecord(borrowID)
	if err != nil {
		return nil, nil, err
	}
	if record.Status != model.BorrowStatusActive {
		return nil, nil, ErrBorrowAlreadyReturned
	}

	now := time.Now()
	record.ReturnTime = &now
	record.Damaged = damaged
	record.Status = model.BorrowStatusReturned
	if err := s.store.UpdateBorrowRecord(record); err != nil {
		return nil, nil, err
	}

	if damaged {
		// 更新道具状态为修护中
		if err := s.store.UpdatePropStatus(record.PropID, model.PropStatusUnderRepair); err != nil {
			return nil, nil, err
		}
		// 自动创建待处理修护工单
		order := &model.RepairOrder{
			PropID:      record.PropID,
			CreatedTime: time.Now(),
			Status:      model.RepairStatusPending,
			Note:        "归还验收发现损坏，自动创建",
		}
		if err := s.store.CreateRepairOrder(order); err != nil {
			return nil, nil, err
		}
		return record, order, nil
	}

	// 未损坏，道具恢复可用
	if err := s.store.UpdatePropStatus(record.PropID, model.PropStatusAvailable); err != nil {
		return nil, nil, err
	}
	return record, nil, nil
}

// CreateRepairOrder 手动创建修护工单
func (s *Service) CreateRepairOrder(propID, note string) (*model.RepairOrder, error) {
	prop, err := s.store.GetProp(propID)
	if err != nil {
		return nil, err
	}
	if prop.Status == model.PropStatusBorrowed {
		return nil, ErrPropHasActiveBorrow
	}
	if prop.Status == model.PropStatusUnderRepair {
		// 已经修护中，检查是否有未完成工单
		if _, err := s.store.GetActiveRepairOrderByProp(propID); err == nil {
			return nil, ErrPropHasActiveRepair
		}
	}
	// 检查是否有未完成工单（冗余）
	if _, err := s.store.GetActiveRepairOrderByProp(propID); err == nil {
		return nil, ErrPropHasActiveRepair
	}

	// 更新道具状态为修护中
	if err := s.store.UpdatePropStatus(propID, model.PropStatusUnderRepair); err != nil {
		return nil, err
	}
	order := &model.RepairOrder{
		PropID:      propID,
		CreatedTime: time.Now(),
		Status:      model.RepairStatusPending,
		Note:        note,
	}
	if err := s.store.CreateRepairOrder(order); err != nil {
		return nil, err
	}
	return order, nil
}

// UpdateRepairOrderStatus 更新修护工单状态
func (s *Service) UpdateRepairOrderStatus(orderID, newStatus string) (*model.RepairOrder, error) {
	order, err := s.store.GetRepairOrder(orderID)
	if err != nil {
		return nil, err
	}
	switch newStatus {
	case model.RepairStatusPending:
		return nil, ErrInvalidRepairTransition // 不能回到待处理
	case model.RepairStatusInProgress:
		if order.Status != model.RepairStatusPending {
			return nil, ErrInvalidRepairTransition
		}
	case model.RepairStatusCompleted:
		// 只有修护中(in_progress)的工单才能标记为已完成，禁止待处理(pending)直接跳过修护环节
		if order.Status != model.RepairStatusInProgress {
			return nil, ErrInvalidRepairTransition
		}
	default:
		return nil, ErrInvalidRepairTransition
	}

	order.Status = newStatus
	if err := s.store.UpdateRepairOrder(order); err != nil {
		return nil, err
	}

	if newStatus == model.RepairStatusCompleted {
		// 工单完成，道具恢复可用
		if err := s.store.UpdatePropStatus(order.PropID, model.PropStatusAvailable); err != nil {
			return nil, err
		}
	}
	return order, nil
}

// GetUnavailableProps 获取所有不可用道具
func (s *Service) GetUnavailableProps() ([]model.Prop, error) {
	var result []model.Prop
	statuses := []string{model.PropStatusBorrowed, model.PropStatusUnderRepair}
	for _, st := range statuses {
		props, err := s.store.ListPropsByStatus(st)
		if err != nil {
			return nil, err
		}
		result = append(result, props...)
	}
	return result, nil
}
