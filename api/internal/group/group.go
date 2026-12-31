// Package group defines office group chat membership in join order.
package group

import "slices"

type Member struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
type Members []Member

func (m Members) CanChange(actor, target int64, add bool) bool {
	if target <= 0 || len(m) == 0 {
		return false
	}
	manager := m[0].ID == actor
	exists := slices.ContainsFunc(m, func(p Member) bool { return p.ID == target })
	if add {
		return manager && !exists
	}
	return exists && (manager || actor == target)
}

func (m Members) IDs() []int64 {
	ids := make([]int64, len(m))
	for i, p := range m {
		ids[i] = p.ID
	}
	return ids
}
