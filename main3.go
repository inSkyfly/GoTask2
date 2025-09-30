package main

import (
	"fmt"
	"math"
)

// 面向对象
type Shape interface {
	Area() int
	Perimeter() int
}

type Rectangle struct {
	long int
	wide int
}

type Circle struct {
	raduis float64
}

func (rect *Rectangle) Area() int {
	return rect.long * rect.wide
}

func (circle *Circle) Area() float64 {
	return circle.raduis * circle.raduis
}

func (rect *Rectangle) Perimeter() int {
	return (rect.long + rect.wide) * 2
}

func (circle *Circle) Perimeter() float64 {
	return 2 * circle.raduis * math.Pi
}

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person
	EmployeeId int
}

func (employee *Employee) PrintInfo() {
	fmt.Println("Name=", employee.Name, "Age=", employee.Age, "EmployeeId=", employee.EmployeeId)
}

func main3() {
	var rect = Rectangle{long: 10, wide: 5}
	var circle = Circle{5}
	var rectArea = rect.Area()
	var rectPerimeter = rect.Perimeter()
	fmt.Printf("rectArea: %d ,rectPerimeter: %d\n", rectArea, rectPerimeter)
	var circleArea = circle.Area()
	var circlePerimeter = circle.Perimeter()
	fmt.Printf("circleArea: %f ,circlePerimeter: %f\n", circleArea, circlePerimeter)

	var employee = Employee{
		Person: Person{
			Name: "张三",
			Age:  18,
		}, EmployeeId: 100}
	employee.PrintInfo()
}
