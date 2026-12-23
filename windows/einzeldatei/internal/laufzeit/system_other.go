//go:build !windows

package laufzeit

import (
	"context"
	"errors"
)

var errNurWindows = errors.New("nur unter Windows verfuegbar")

func system32() (string, error) { return "", errNurWindows }

func sperren(string) (func(), error) { return nil, errNurWindows }

func ausfuehren(context.Context, string, ...string) (int, error) { return 0, errNurWindows }
