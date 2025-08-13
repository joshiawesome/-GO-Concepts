package concurrency

import (
	"fmt"
	"time"
)

/**
 * The following code results in a race condition.
 * The code will run all tasks at the same time and exists - so nothing is printed.
 */

// func New() {

// 	go execute("program 1", done)
// 	go execute("program 2", done)
// 	go slowExecute("program 3", done)
// 	go execute("program 4", done)

// }

/**
 * The following code creates a channel that can be used to signal when a task is completed.
 * The channel is used by multiple tasks to signal when they are completed. Having only one
 * <- done means the program waits for a task to complete and then exits - which is why we have
 * to call <-done for each task.
 */

// func New() {

// 	done := make(chan bool)

// 	go execute("program 1", done)
// 	go execute("program 2", done)
// 	go slowExecute("program 3", done)
// 	go execute("program 4", done)

// 	<-done
// 	<-done
// 	<-done
// 	<-done
// }

/**
 * To simolify the code above, we can use a slice of channels.
 */

// func New() {
// 	dones := make([]chan bool, 4)

// 	dones[0] = make(chan bool)
// 	dones[1] = make(chan bool)
// 	dones[2] = make(chan bool)
// 	dones[3] = make(chan bool)

// 	go execute("program 1", dones[0])
// 	go execute("program 2", dones[1])
// 	go slowExecute("program 3", dones[2])
// 	go execute("program 4", dones[3])

// 	for _, done := range dones {
// 		<-done
// 	}
// }

/**
 * There is a more simpler version of the code above. We get a deadlock because we are not
 * closing the channel for the slowExecute function.
 * 'GO' does not know when it will run out of values in the channel.
 */

func New() {
	// done := make(chan bool)

	// go execute("program 1", done)
	// go execute("program 2", done)
	// go slowExecute("program 3", done)
	// go execute("program 4", done)

	// // for i := 0; i < 4; i++ {
	// // 	<-done
	// // }

	// for range done {
	// 	<-done
	// }

	defer println("Hello a")
	defer println("Hello b")
	defer println("Hello c")
	println("Hello z")
	// deferExample()
	for i := 0; i < 5; i++ {
		defer fmt.Printf("Hello World %d\n", i)
	}

}

func execute(message string, ch chan bool) {
	println("EXECUTING: " + message)
	ch <- true

}

func slowExecute(message string, ch chan bool) {
	time.Sleep(5 * time.Second)
	println("SLOW EXECUTING: " + message)
	ch <- true
	close(ch)
}

func deferExample() {

	for i := 0; i < 5; i++ {
		defer fmt.Printf("Hello World %d\n", i)
	}
}
