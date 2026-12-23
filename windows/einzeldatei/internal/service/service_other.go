//go:build !windows

package service

import (
	"context"
	"errors"
)

var errNurWindows = errors.New("nur unter Windows verfuegbar")

func Install(string, []string) error { return errNurWindows }

func Start() error { return errNurWindows }

func RestartAfterCrash() error { return errNurWindows }

func Stop(context.Context) error { return errNurWindows }

func Status() (Zustand, string, error) { return NichtEingerichtet, "", errNurWindows }

func Remove() error { return errNurWindows }

func Run(func(context.Context) error) error { return errNurWindows }
