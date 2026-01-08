package main

import "os/exec"

func checkDeps(name string) error {
	_, err := exec.LookPath(name)
	if err != nil {
		return err
	}

	return nil
}
