package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Hirachi5821/task-5/pkg/conveyer"
	"github.com/Hirachi5821/task-5/pkg/handlers"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := conveyer.New(1)
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	if err := c.Send("input", "hello"); err != nil {
		cancel()
		<-done
		return err
	}
	result, err := c.Recv("output")
	cancel()
	runErr := <-done
	if err != nil {
		return err
	}
	if runErr != nil {
		return runErr
	}
	fmt.Println(result)
	return nil
}
