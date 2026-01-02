package main
import (
	"fmt"
)
func Sum(x,y int) int{
	return x+y
}

func log(level string, messages ...string) {
    fmt.Println(level, messages)
}

func main(){

// var a[5] int
// var name [5] string
// num := [...]int {1,2,3,5}
// num1 := [6]int{1,2}
// num2 := num1
// num1 = [6]int {2,2,2,2}

// var slice0 [] int 
// slice := [] int {1,3,4}
// slice1 := make([] int , 5)
// slicenum := num[0:]
// slicenum[0] = 100000
// fmt.Println(len(a))
// fmt.Println(num)
// fmt.Println("num1 is ",num1)
// fmt.Println(num2)

//this is slice 
// fmt.Println(len(slice0))
// fmt.Println(slice0)
// fmt.Println("This is slice", slice)
// fmt.Println("This is slice1", len(slice1))
// fmt.Println(slicenum)


// this is map
res := Sum(12,333)
map1 := make(map[string]int)
map1["SARVESH"] = 1
m := map[string]string{

	"sarvesh":"susi",
	"shailesh":"susi",
}
// b2 :=log("INFO", "Server started")
log("ERROR", "DB down", "Retrying")


fmt.Println(map1["SARVESH"])
fmt.Println(m["sarvesh"])
 for k,v := range m {
	fmt.Println(k,v)
 }
fmt.Println(res)


}