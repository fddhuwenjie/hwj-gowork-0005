package store

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"opera-prop-repair/internal/model"
)

var (
	ErrPropNotFound        = errors.New("道具不存在")
	ErrBorrowNotFound      = errors.New("借用记录不存在")
	ErrRepairNotFound      = errors.New("修护工单不存在")
	ErrActiveBorrowExists  = errors.New("存在进行中的借用记录")
	ErrActiveRepairExists  = errors.New("存在未完成的修护工单")
)

// MemoryStore 是线程安全的内存存储实现
type MemoryStore struct {
	mu            sync.RWMutex
	props         map[string]*model.Prop
	borrows       map[string]*model.BorrowRecord
	repairs       map[string]*model.RepairOrder
	propSeq       int
	borrowSeq     int
	repairSeq     int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		props:   make(map[string]*model.Prop),
		borrows: make(map[string]*model.BorrowRecord),
		repairs: make(map[string]*model.RepairOrder),
	}
}

func (s *MemoryStore) nextPropID() string {
	s.propSeq++
	return fmt.Sprintf("prop-%d", s.propSeq)
}

func (s *MemoryStore) nextBorrowID() string {
	s.borrowSeq++
	return fmt.Sprintf("borrow-%d", s.borrowSeq)
}

func (s *MemoryStore) nextRepairID() string {
	s.repairSeq++
	return fmt.Sprintf("repair-%d", s.repairSeq)
}

// CreateProp 新增道具
func (s *MemoryStore) CreateProp(name, category string) (*model.Prop, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prop := &model.Prop{
		ID:       s.nextPropID(),
		Name:     name,
		Category: category,
		Status:   model.PropStatusAvailable,
	}
	s.props[prop.ID] = prop
	return prop, nil
}

// GetProp 获取指定道具
func (s *MemoryStore) GetProp(id string) (*model.Prop, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.props[id]
	if !ok {
		return nil, ErrPropNotFound
	}
	// 返回副本以避免外部修改
	cp := *p
	return &cp, nil
}

// UpdatePropStatus 更新道具状态
func (s *MemoryStore) UpdatePropStatus(id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.props[id]
	if !ok {
		return ErrPropNotFound
	}
	p.Status = status
	return nil
}

// ListPropsByStatus 按状态列出道具
func (s *MemoryStore) ListPropsByStatus(status string) ([]model.Prop, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []model.Prop
	for _, p := range s.props {
		if p.Status == status {
			result = append(result, *p)
		}
	}
	return result, nil
}

// CreateBorrowRecord 创建借用记录
func (s *MemoryStore) CreateBorrowRecord(record *model.BorrowRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if record.ID == "" {
		record.ID = s.nextBorrowID()
	}
	s.borrows[record.ID] = record
	return nil
}

// GetBorrowRecord 获取借用记录
func (s *MemoryStore) GetBorrowRecord(id string) (*model.BorrowRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.borrows[id]
	if !ok {
		return nil, ErrBorrowNotFound
	}
	cp := *b
	return &cp, nil
}

// GetActiveBorrowByProp 获取指定道具的进行中借用记录
func (s *MemoryStore) GetActiveBorrowByProp(propID string) (*model.BorrowRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, b := range s.borrows {
		if b.PropID == propID && b.Status == model.BorrowStatusActive {
			cp := *b
			return &cp, nil
		}
	}
	return nil, ErrBorrowNotFound
}

// UpdateBorrowRecord 更新借用记录
func (s *MemoryStore) UpdateBorrowRecord(record *model.BorrowRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.borrows[record.ID]; !ok {
		return ErrBorrowNotFound
	}
	s.borrows[record.ID] = record
	return nil
}

// CreateRepairOrder 创建修护工单
func (s *MemoryStore) CreateRepairOrder(order *model.RepairOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if order.ID == "" {
		order.ID = s.nextRepairID()
	}
	s.repairs[order.ID] = order
	return nil
}

// GetRepairOrder 获取修护工单
func (s *MemoryStore) GetRepairOrder(id string) (*model.RepairOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.repairs[id]
	if !ok {
		return nil, ErrRepairNotFound
	}
	cp := *r
	return &cp, nil
}

// GetActiveRepairOrderByProp 获取指定道具的未完成修护工单（pending 或 in_progress）
func (s *MemoryStore) GetActiveRepairOrderByProp(propID string) (*model.RepairOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.repairs {
		if r.PropID == propID && (r.Status == model.RepairStatusPending || r.Status == model.RepairStatusInProgress) {
			cp := *r
			return &cp, nil
		}
	}
	return nil, ErrRepairNotFound
}

// UpdateRepairOrder 更新修护工单
func (s *MemoryStore) UpdateRepairOrder(order *model.RepairOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.repairs[order.ID]; !ok {
		return ErrRepairNotFound
	}
	s.repairs[order.ID] = order
	return nil
}

// 确保 time 导入被使用
var _ = time.Now
