package main

import (
	"fmt"
	"sync"
)

func corruptedData() {
	wg := sync.WaitGroup{}
	N := 10
	arr := []int{}
	wg.Add(N)
	for i := 0; i < N; i++ {
		go func() {
			arr = append(arr, i)
			wg.Done()
		}()
	}
	wg.Wait()
	fmt.Println(arr)
}

func correctDataShadowing() {
	wg := sync.WaitGroup{}
	N := 10
	arr := []int{}
	wg.Add(N)
	for i := 0; i < N; i++ {
		i := i
		go func() {
			arr = append(arr, i)
			wg.Done()
		}()
	}
	wg.Wait()
	fmt.Println(arr)
}

func correctDataArg() {
	wg := sync.WaitGroup{}
	N := 10
	arr := []int{}
	wg.Add(N)
	for i := 0; i < N; i++ {
		go func(i int) {
			arr = append(arr, i)
			wg.Done()
		}(i)
	}
	wg.Wait()
	fmt.Println(arr)
}

func main() {
	corruptedData()
	correctDataShadowing()
	correctDataArg()
}
