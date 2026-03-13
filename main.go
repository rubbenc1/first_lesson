package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	// "strings"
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

func dirTree(out io.Writer, path string, printFiles bool)error{
	if printFiles {
		return traverseDirectoriesAndFiles(out, path, "")
	}else {
		return traverseDirectories(out, path, "")
	}

}

func traverseDirectories(out io.Writer, path, prefix string)error{
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	var filtered []fs.DirEntry
	for _, entry := range entries {
		if entry.IsDir(){
			filtered = append(filtered, entry)
		}
	}
	for i, entry := range filtered {
		isLast := i == len(filtered) - 1
		var graphic string
		if isLast {
			graphic = "└───"
		}else {
			graphic = "├───"
		}
		fmt.Fprintf(out, "%s%s%s\n", prefix, graphic, entry.Name())
		if entry.IsDir() {
			var newPrefix string
			if isLast {
				newPrefix = prefix + "\t"
			}else {
				newPrefix = prefix + "|   "
			}
			newPath := filepath.Join(path, entry.Name())
			if err := traverseDirectories(out, newPath, newPrefix); err != nil {
				return err
			}
		}
	}

	return nil
}

func traverseDirectoriesAndFiles(out io.Writer, path, prefix string)error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for i, entry := range entries {
		isLast := i == len(entries) - 1
		var graphic string
		if isLast {
			graphic = "└───"
		}else {
			graphic = "├───"
		}
		if entry.IsDir() {
			var newPrefix string
			if isLast {
				newPrefix = prefix + "\t"
			}else {
				newPrefix = prefix + "|   "
			}
			newPath := filepath.Join(path, entry.Name())
			fmt.Fprintf(out, "%s%s%s\n", prefix, graphic, entry.Name())
			traverseDirectoriesAndFiles(out, newPath, newPrefix)
		}else {
			info, err := entry.Info()
			if err !=nil {
				return err
			}
			if info.Size() == 0{
				fmt.Fprintf(out, "%s%s%s (empty)\n", prefix, graphic, entry.Name())
			}else {
				fmt.Fprintf(out, "%s%s%s (%db)\n", prefix, graphic, entry.Name(),info.Size())
			}
		}
	}
	return nil
}