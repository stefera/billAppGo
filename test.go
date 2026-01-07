package main

import "fmt"

func main() {

	var name = "Sam"

	
	var secondName string = "Tefera"

	middleName := "Tereda"

	age:= 34.15



	// fmt.Println("Hello " + name + " " + middleName + " " + secondName + "!"  )
	// fmt.Println( age )
	// fmt.Printf("I want to say that you should read %v because it will make you %v", age, middleName)

	fmt.Printf("I want to say hi, my name is %q %q %q and I am %0.1f years old \n", name, middleName, secondName, age)

	fmt.Printf("and this is my second line of %v code that was written in the year %0.1f, %t?", name, age, true)
}

// declare vars in all three ways, in and out of a function and print them out


