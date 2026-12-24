//go:build !windows

package main

import "errors"

type panel struct{}

func newPanel(string, string, bool) (*panel, error) {
	return nil, errors.New("the native panel is Windows only")
}

func (*panel) run() {}
