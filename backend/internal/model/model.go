// Package model defines the boundary between Navloom and model inference.
package model

import (
	"context"
	"errors"
	"os"
)

// Provider emits response text incrementally and respects cancellation.
type Provider interface {
	Stream(ctx context.Context, prompt string, emit func(string) error) error
}

type Info struct {
	Mode string `json:"mode"`
	Name string `json:"name"`
}

// FromEnv selects a provider using server-side configuration only.
func FromEnv() (Provider, Info, error) {
	switch os.Getenv("NAVLOOM_MODEL_MODE") {
	case "", "mock":
		return Mock{}, Info{Mode: "mock", Name: "Demo model"}, nil
	case "live":
		name := os.Getenv("NAVLOOM_MODEL")
		p, err := NewOpenAI(os.Getenv("NAVLOOM_MODEL_BASE_URL"), name, os.Getenv("NAVLOOM_MODEL_API_KEY"))
		return p, Info{Mode: "live", Name: name}, err
	default:
		return nil, Info{}, errors.New("NAVLOOM_MODEL_MODE must be mock or live")
	}
}

// Mock is an explicitly labelled, deterministic, offline provider.
type Mock struct{}

func (Mock) Stream(ctx context.Context, prompt string, emit func(string) error) error {
	for _, chunk := range []string{"This is a demo response, not AI inference.\n\n", "Your prompt: ", prompt, "\n\nConfigure a model endpoint to enable live responses."} {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := emit(chunk); err != nil {
			return err
		}
	}
	return nil
}
