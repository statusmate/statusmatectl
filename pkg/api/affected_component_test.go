package api

import (
	"reflect"
	"testing"
)

func TestAggregateAffectedComponents(t *testing.T) {
	upd := func(comps ...AffectedComponent) Update[string] {
		return Update[string]{Components: comps}
	}
	ac := func(id int, impact ImpactType) AffectedComponent {
		return AffectedComponent{Component: id, Impact: impact}
	}

	t.Run("empty", func(t *testing.T) {
		if got := AggregateAffectedComponents[string](nil); len(got) != 0 {
			t.Fatalf("got %v, want empty", got)
		}
	})

	t.Run("dedupes keeping most severe impact", func(t *testing.T) {
		updates := []Update[string]{
			upd(ac(1, ImpactTypeDegradedPerformance)),
			upd(ac(1, ImpactTypeMajorOutage), ac(2, ImpactTypePartialOutage)),
			upd(ac(1, ImpactTypeOperational)),
		}
		got := AggregateAffectedComponents(updates)
		want := []AffectedComponent{
			{Component: 1, Impact: ImpactTypeMajorOutage},
			{Component: 2, Impact: ImpactTypePartialOutage},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("resolved incident still reports real impact", func(t *testing.T) {
		// A resolution update resets every component to operational; the
		// component must still be reported with the severity it reached.
		updates := []Update[string]{
			upd(ac(7, ImpactTypeMajorOutage)),
			upd(ac(7, ImpactTypeOperational)),
		}
		got := AggregateAffectedComponents(updates)
		want := []AffectedComponent{{Component: 7, Impact: ImpactTypeMajorOutage}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("preserves first-appearance order", func(t *testing.T) {
		updates := []Update[string]{
			upd(ac(3, ImpactTypeOperational), ac(1, ImpactTypeOperational)),
			upd(ac(2, ImpactTypeOperational)),
		}
		got := AggregateAffectedComponents(updates)
		var ids []int
		for _, c := range got {
			ids = append(ids, c.Component)
		}
		if want := []int{3, 1, 2}; !reflect.DeepEqual(ids, want) {
			t.Fatalf("ids = %v, want %v", ids, want)
		}
	})
}
