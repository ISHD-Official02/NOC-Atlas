//go:build !windows && !linux

package main

func acquireSingleInstance() (release func(), acquired bool, err error) {
	return func() {}, true, nil
}
