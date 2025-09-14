package utils

import (
	"fmt"
	"io/ioutil"
	"path/filepath"
)

// GetAllFiles get all files recursively
func GetAllFiles(path string) []string {
	files, err := ioutil.ReadDir(path)

	if err != nil {
		fmt.Printf(err.Error())
	}

	var paths []string
	for _, file := range files {
		name := filepath.Join(path, file.Name())
		if file.IsDir() {
			paths = append(
				paths,
				GetAllFiles(name)...,
			)
		} else {
			paths = append(paths, name)
		}
	}
	return paths
}
