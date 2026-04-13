
package main
import ("fmt"
"sync")

func main() {
    nums:= []int{1,2,3,4,5}
    ch1 := make(chan int)
    
    var wg sync.WaitGroup
    
    for _,v := range nums{
        wg.Add(1)
        go func(val int){
            defer wg.Done()
            ch1 <- val*val
        }(v)
    }
    go func(){
        wg.Wait()
        close(ch1)
    }()
    
    
    for val:= range ch1{
        fmt.Println(val)
    }
    

}