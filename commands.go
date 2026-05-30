package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	handlers map[string]func(*state,command) error
}

func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.handlers[cmd.name]
	if !ok {
		return fmt.Errorf("command %s not found", cmd.name)
	}
	return handler(s, cmd)
}
func (c *commands) register(name string, handler func(*state,command) error) {
	c.handlers[name] = handler
}