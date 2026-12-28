package catalog

import "sync"

type Outcome struct {
	Member string
	BookID int
	Err    error
}

func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	attempts := make(chan Outcome)
	var wg sync.WaitGroup
	for k, member := range members {
		wg.Go(func() {
			for i := range ids {
				id := ids[(k+i)%len(ids)]
				err := reg.Borrow(id, member)
				attempts <- Outcome{Member: member, BookID: id, Err: err}
			}
		})
	}
	go func() {
		wg.Wait()
		close(attempts)
	}()

	var outcomes []Outcome
	for attempt := range attempts {
		outcomes = append(outcomes, attempt)
	}
	return outcomes
}

type Summary struct {
	Borrowed  int
	Rejected  int
	PerMember map[string]int
}

func Summarize(outcomes []Outcome) Summary {
	summary := Summary{PerMember: make(map[string]int)}
	for _, outcome := range outcomes {
		if outcome.Err == nil {
			summary.Borrowed++
			summary.PerMember[outcome.Member]++
		} else {
			summary.Rejected++
		}
	}
	return summary
}
