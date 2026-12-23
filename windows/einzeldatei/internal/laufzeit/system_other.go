//go:build !windows

package laufzeit

import (
	"context"
	"errors"
)

var errNurWindows = errors.New("nur unter Windows verfuegbar")

func system32() (string, error) { return "", errNurWindows }

func sperren(path string) (func(), error) { return Sperren(path, "") }

// Sperren gibt es nur unter Windows.
func Sperren(string, string) (func(), error) { return nil, errNurWindows }

func ausfuehren(context.Context, string, ...string) (int, error) { return 0, errNurWindows }
