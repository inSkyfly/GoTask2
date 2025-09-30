package main

import "fmt"

func main1() {
	// i := 20
	// var p *int = &i
	// var result = pointer(p)
	// fmt.Printf("增加后的值: %d\n", result)

	var arr = []int{1, 2, 3, 4}
	var slice *[]int = &arr
	fmt.Println("数组地址：", slice)
	var resultArr = pointSlice(slice)
	fmt.Println("计算后的数组地址：", &resultArr, ", 数组: ", resultArr)

}

// 指针
func pointer(p *int) int {
	return *p + 10
}

// 指针切片，数组值*2
func pointSlice(slice *[]int) []int {
	var arr = *slice
	for i := 0; i < len(arr); i++ {
		arr[i] = arr[i] * 2
	}
	return arr
}
