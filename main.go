package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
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
		return traverseDirectoriesAndFiles(out, path, "", printFiles)
}

func traverseDirectoriesAndFiles(out io.Writer, path, prefix string, printFiles bool)error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for i, entry := range entries {
		isLast := i == len(entries) - 1
		graphic:="├───"
		if isLast {
			graphic = "└───"
		}
		if entry.IsDir() {
			newPrefix:=prefix + "|   "
			if isLast {
				newPrefix = prefix + "\t"
			}
			newPath := filepath.Join(path, entry.Name())
			fmt.Fprintf(out, "%s%s%s\n", prefix, graphic, entry.Name())
			if err:=traverseDirectoriesAndFiles(out, newPath, newPrefix, printFiles); err !=nil{
				return nil
			}
		}else if printFiles{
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