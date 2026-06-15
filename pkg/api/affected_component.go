package api

import (
	"time"
)

type AffectedComponent struct {
	ID        *int       `json:"id,omitempty"`
	UUID      *string    `json:"uuid,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	Component int        `json:"component"`
	Impact    ImpactType `json:"impact"`
}

func NewAffectedComponent(component int, impact ImpactType) *AffectedComponent {
	return &AffectedComponent{
		Component: component,
		Impact:    impact,
	}
}

// AggregateAffectedComponents collects every component touched across an
// incident's (or maintenance's) updates, deduped by component ID and keeping the
// most severe impact each component reached. Order follows first appearance.
//
// Keeping the most severe impact (rather than the latest) matters because
// resolving an incident emits a final update that resets every component to
// operational; a latest-wins strategy would then report nothing as affected.
func AggregateAffectedComponents[T any](updates []Update[T]) []AffectedComponent {
	result := make([]AffectedComponent, 0)
	index := make(map[int]int)
	for _, u := range updates {
		for _, ac := range u.Components {
			if i, ok := index[ac.Component]; ok {
				if ImpactSeverity(ac.Impact) > ImpactSeverity(result[i].Impact) {
					result[i].Impact = ac.Impact
				}
				continue
			}
			index[ac.Component] = len(result)
			result = append(result, AffectedComponent{Component: ac.Component, Impact: ac.Impact})
		}
	}
	return result
}
