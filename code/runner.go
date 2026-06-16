package main

import (
	"fmt"

	"oj.com/helper"
)

func main() {
	// cmd := exec.Command("go", "run", "./code_sample/sample.go")
	// var out, stdErr bytes.Buffer
	// cmd.Stderr = &stdErr
	// cmd.Stdout = &out
	// stdinPipe, err := cmd.StdinPipe()
	// if err != nil {
	// 	log.Fatalln(err)
	// }
	// io.WriteString(stdinPipe, "23 11\n")
	// if err := cmd.Run(); err != nil {
	// 	log.Fatalln(err, stdErr.String())
	// }
	// fmt.Println(out.String())
	// fmt.Println(out.String() == "34\n")

	// problem := models.Problem{MaxMem: 100, MaxRuntime: 100}
	// testCase := models.TestCase{Input: "2 3\n", Output: "6\n"}
	// WA := make(chan string, 1) // wrong answer
	// OOM := make(chan int, 1)   // out of Memory
	// CE := make(chan int, 1)    // run code command error
	// AC := make(chan int, 1)    // accepted
	// EC := make(chan error, 1)  // error occour when code running

	// go helper.RunCode("../code/code_sample/sample.go", problem, &testCase, WA, OOM, CE, AC, EC)

	// select {
	// case output := <-WA:
	// 	fmt.Printf(" ======= WA CHAN RETURN, %s ======== ", strings.TrimSuffix(output, "\n"))
	// case <-OOM:
	// 	fmt.Printf(" ======= OOM CHAN RETURN ======== ")
	// case <-CE:
	// 	fmt.Printf(" ======= CE CHAN RETURN ======== ")
	// case s := <-EC:
	// 	fmt.Printf(" ======= EC CHAN RETURN, %s======== ", s)
	// case <-AC:
	// 	fmt.Printf(" ======= AC CHAN RETURN ======== ")
	// }
	isValid, err := helper.CheckGoCodeValid("../code/code_sample/sample.go")
	if err == nil {
		fmt.Printf(" ===== code is valid: %v", isValid)
	}

}
