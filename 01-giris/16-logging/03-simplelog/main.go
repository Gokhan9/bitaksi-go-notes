package main

import (
	"errors"
	"flag"
)

func main() {

	logLevel := flag.Int("loglevel", 0, "an integer value (0-4)")
	flag.Parse()

	SetLogLevel(Level(*logLevel))

	Trace.Println("Main started")
	loop()

	err := errors.New("sample error")
	Error.Println(err.Error())
	Trace.Println("Main completed")
}

func loop() {
	Trace.Println("Loop started")
	for i := 0; i < 10; i++ {
		Info.Println("Counter value is:", i)
	}
	Warning.Println("The counter variable is not being used")
	Trace.Println("Loop completed")
}
