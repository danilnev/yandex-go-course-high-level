package main

import (
	"context"
	"sync"
)

func ParallelMapCtx(ctx context.Context, inputs []int, fn func(int) int, workers int) ([]int, error) {
	ch := make(chan struct{}, workers)

	wg := sync.WaitGroup{}

	resultInputs := make([]int, len(inputs))

	if ctx.Err() != nil {
		return []int{}, ctx.Err()
	}

	for i, item := range inputs {

		ch <- struct{}{}

		wg.Add(1)

		go func(i int, item int) {
			defer wg.Done()
			defer func() { <-ch }()

			resultInputs[i] = fn(item)
		}(i, item)

		if ctx.Err() != nil {
			return []int{}, ctx.Err()
		}

	}

	wg.Wait()

	return resultInputs, nil

}
