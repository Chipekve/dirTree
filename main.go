package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	out := os.Stdout
	if !(len(os.Args) == 2 || len(os.Args) == 3) {
		panic("usage go run main.go . [-f]")
	}
	path := os.Args[1]
	printFiles := len(os.Args) == 3 && os.Args[2] == "-f"
	err := dirTree(out, path, printFiles)
	if err != nil {
		panic(err.Error())
	}
}

func dirTree(out io.Writer, path string, printFiles bool) error {
	return printDir(out, path, printFiles, "")
}

func printDir(out io.Writer, path string, printFiles bool, prefix string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	var filtered []os.DirEntry
	for _, e := range entries {
		if e.Name()[0] != '.' {
			filtered = append(filtered, e)
		}
	}

	if !printFiles {
		var dirsOnly []os.DirEntry
		for _, e := range filtered {
			if e.IsDir() {
				dirsOnly = append(dirsOnly, e)
			}
		}
		filtered = dirsOnly
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Name() < filtered[j].Name()
	})

	for i, e := range filtered {
		connector := "├───"
		if i == len(filtered)-1 {
			connector = "└───"
		}

		name := e.Name()
		if !e.IsDir() {
			info, _ := e.Info()
			if info.Size() == 0 {
				name += " (empty)"
			} else {
				name = fmt.Sprintf("%s (%db)", name, info.Size())
			}
		}
		fmt.Fprintf(out, "%s%s%s\n", prefix, connector, name)
		if e.IsDir() {
			var newPrefix string
			if i == len(filtered)-1 {
				newPrefix = prefix + "\t"
			} else {
				newPrefix = prefix + "│\t"
			}
			printDir(out, filepath.Join(path, e.Name()), printFiles, newPrefix)
		}
	}
	return nil
}
