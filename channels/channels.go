package main

import (
	"fmt"
	"sync"
)

func sender(sharedCh chan<- int){
	for i:=0;i<10;i++{
		sharedCh <-i
	}
	close(sharedCh)
	
}

func receiver(sharedCh<-chan int) {
	for value := range sharedCh{
		fmt.Printf("\n\nJob processed by: %v",value)
	}	
}

func main(){
	sharedCh := make(chan int)

	var wg sync.WaitGroup

	wg.Go(func(){
		receiver(sharedCh)
	})

	sender(sharedCh)
	

	wg.Wait()
}