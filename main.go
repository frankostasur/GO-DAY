package main

import "fmt"

func main() {
    greetings := "hello"
    name := "Frank"
    age := 21
    course := "Computer Science"

    
greeting(greetings, name,  course, age )

}
func greeting(greetings, name,  course string, age int){
	
	fmt.Println( greetings ,"am", name ,"with" ,age ,"years","studying ", course)
}