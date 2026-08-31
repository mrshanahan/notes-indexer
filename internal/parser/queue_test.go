package parser

import (
	"fmt"
	"reflect"
	"testing"
)

type diffResult struct {
	index int
	left  int
	right int
}

func (r diffResult) String() string {
	return fmt.Sprintf("idx=%d/left=%d/right=%d", r.index, r.left, r.right)
}

func TestFullEnqueueDequeue(t *testing.T) {
	sizes := []int{5, 9, 10, 20, 50}
	for _, sz := range sizes {
		t.Run(fmt.Sprintf("%d", sz), func(s *testing.T) {
			q := newQueue[int]()
			enqueued := []int{}
			for i := range sz {
				q.Enqueue(i)
				enqueued = append(enqueued, i)
			}
			dequeued := []int{}
			for i := range sz {
				x, err := q.Dequeue()
				if err != nil {
					s.Errorf("error during dequeue of %d: %s", i, err)
				}
				dequeued = append(dequeued, *x)
			}
			if !reflect.DeepEqual(enqueued, dequeued) {
				diffs := []diffResult{}
				for i := range sz {
					if enqueued[i] != dequeued[i] {
						diffs = append(diffs, diffResult{i, enqueued[i], dequeued[i]})
					}
				}
				s.Errorf("enqueued and dequeued sequences do not match: %v", diffs)
			}
		})
	}

}

func TestContinuousEnqueueDequeue(t *testing.T) {
	numOps := []int{5, 9, 10, 15, 20, 50}
	for _, ops := range numOps {
		t.Run(fmt.Sprintf("%d", ops), func(s *testing.T) {
			q := newQueue[int]()
			for i := range ops {
				q.Enqueue(i)
				i2, err := q.Dequeue()
				if err != nil {
					s.Errorf("unexpected error on dequeue: %s", err)
				}
				if i != *i2 {
					s.Errorf("invalid result on operation %d: expected %d, got %d", i+1, i, i2)
				}
			}
		})
	}
}
