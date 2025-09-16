package internal

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Files       []string
	RequiredTag string
}

// GetConfig returns Config based on the command line arguments and `.go` files
// found at the specified path or
func GetConfig() (Config, error) {
	dir := flag.String("dir", "", "dir to check go files for required build tag")
	file := flag.String("file", "", "go file to check for required build tag")
	recursive := flag.Bool("recursive", false, "descend into subdirectories; recursively check go files for required build tag")
	tag := flag.String("tag", "", "required build constraint tag to check")
	flag.Parse()

	var result Config

	if *dir == "" && *file == "" {
		return result, errors.New("at least one of -dir or -file must be specified and non-empty")
	}
	if *dir != "" && *file != "" {
		return result, errors.New("only one of -dir or -file may be specified")
	}
	if *tag == "" {
		return result, errors.New("-tag must be specified")
	}
	if *dir == "" && *recursive {
		return result, errors.New("-recursive may only be specified with -dir")
	}

	result.RequiredTag = *tag // begin populating the result

	if *file != "" { // single filename specified - return in here
		if !strings.HasSuffix(*file, ".go") {
			return result, errors.New("-file value must end with '.go'")
		}

		result.Files = []string{*file} //singleton
		return result, nil
	}

	var err error

	if *recursive {
		result.Files, err = goFilesInPathRecursive(*dir)
		if err != nil {
			return result, fmt.Errorf("recursively collecting files from %q: %w", *dir, err)
		}

		return result, nil
	}

	result.Files, err = goFilesInPath(*dir)
	if err != nil {
		return result, fmt.Errorf("nonrecursively collecting files from %q: %w", *dir, err)
	}

	return result, nil
}

func goFilesInPathRecursive(path string) ([]string, error) {
	var result []string

	walk := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return fmt.Errorf("cannot walk into %q: %w", path, err)
		}

		if info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}

		result = append(result, path)

		return nil
	}

	err := filepath.Walk(path, walk) // recurse down the specified path
	if err != nil {
		return result, fmt.Errorf("walking %q: %w", path, err)
	}

	return result, nil
}

func goFilesInPath(path string) ([]string, error) {
	var result []string

	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return result, fmt.Errorf("reading directory %q: %w", path, err)
	}

	for _, dirEntry := range dirEntries {
		if dirEntry.IsDir() || !strings.HasSuffix(dirEntry.Name(), ".go") {
			continue
		}
		result = append(result, filepath.Join(path, dirEntry.Name()))
	}

	return result, nil
}
