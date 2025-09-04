package report

import (
	"sync"
)

// ReportType meanings
const (
	HR ReportType = iota
	IT
	PR
)

// consts
const AmountReportTypes = 3

type (
	// ReportType defines the type of report.
	ReportType int

	// Report is a structure that stores information about Id and ReportType.
	Report struct {
		Id   int        `json:"id"`
		Type ReportType `json:"report_type"`
	}

	// reportQueue is a queue consisting of elements of the Report type.
	reportQueue struct {
		elems []*Report
		mutex sync.Mutex
	}
)

// NewReportQueue creates a queue.
func NewReportQueue() *reportQueue {
	return &reportQueue{
		elems: make([]*Report, 0),
		mutex: sync.Mutex{},
	}
}

// Add adds an item to the end of the queue.
func (q *reportQueue) Add(elem *Report) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.elems = append(q.elems, elem)
}

// Remove removes an item from the beginning of the queue.
func (q *reportQueue) Remove() *Report {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if len(q.elems) == 0 {
		return nil
	}

	removingElem := q.elems[0]
	q.elems = q.elems[1:]
	return removingElem
}

// Size returns report queue size.
func (q *reportQueue) Size() int {
	return len(q.elems)
}
