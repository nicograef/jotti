//go:build !windows

package main

func sperreKonsole() (bool, error) { return true, nil }
