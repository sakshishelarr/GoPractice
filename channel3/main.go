package main
import "fmt"

func eve(nums []int, chan1 chan int)chan int{
    for _,val:= range nums{
        if val%2 ==0{
            chan1<-val
            
        }
    }
    close (chan1)
    return chan1
}

func odd(nums []int, chan2 chan int)chan int{
    for _,val:=range nums{
        if val%2!=0{
            chan2<-val
        }
    }
    close (chan2)
    return chan2
}

func sum(chanShared chan int) int{
    sum :=0
    for val:= range chanShared{
        sum += val
    }
    return sum
}

func main() {
    nums := []int{1,2,4,7,9,10,13}
    
    chan1 := make(chan int,0)
    chan2 := make(chan int,0)
    
  
    go eve(nums,chan1)
    go odd(nums,chan2)
    
  
    eveSum:=sum(chan1)
    oddSum:=sum(chan2)
    
    fmt.Printf("Even sum: %v\n",eveSum)
    fmt.Printf("Odd sum: %v",oddSum)

}