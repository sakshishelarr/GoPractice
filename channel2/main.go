package main

import ("fmt"
"sync"
)

func worker(id int, ch1<-chan int, ch2 chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for val:= range ch1{
		ch2<-val*val
	}
}

func main(){
	var wg sync.WaitGroup
	nums := []int{1,2,3,4,5}
	ch1 := make(chan int,20)
	ch2 := make(chan int,20)

	for i,_ := range nums{
		wg.Add(1)
		go worker(i,ch1,ch2,&wg)
	}


	for jobs:=1;jobs<=20;jobs++{
		ch1<-jobs
	}
	close(ch1)
	
	wg.Wait()
	close(ch2)
	for val:=range ch2{
		fmt.Println(val)
	}

}