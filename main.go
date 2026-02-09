package main

import (
	"archive/zip"
	"flag"
	"io"
	"log"
	"os"
	"path"
	"strings"
	"sync"
)

func main() {
	pathToFile := fetchPathToFile()

	r, err := zip.OpenReader(pathToFile)
	if err != nil {
		log.Fatal(err)
	}

	defer r.Close()

	dir := fetchDir(pathToFile)

	if err := os.Mkdir(dir, 0777); err != nil && !os.IsExist(err) {
		log.Fatal("Failed to create directory ", err)
	}

	var wg sync.WaitGroup
	for i := range r.File {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if !matchFileName(r.File[i].Name, dir) {
				return
			}
			rc, err := r.File[i].Open()
			if err != nil {
				log.Println("Failed to open file")
				return
			}
			defer rc.Close()
			f, err := os.Create(r.File[i].Name)
			if err != nil {
				log.Println("Failed to create output file", i, r.File[i].Name)
				return
			}
			defer f.Close()
			if _, err := io.Copy(f, rc); err != nil {
				log.Println("Failed to copy data to destination file", f.Name())
				return
			}
		}(i)
	}
	wg.Wait()
}

func fetchPathToFile() string {
	var pathToFile string
	flag.StringVar(&pathToFile, "pathToFile", "", "pathToFile to file to extract")
	flag.Parse()
	if pathToFile == "" {
		log.Fatal("Path to file is required")
	}
	return pathToFile
}

func fetchDir(pathToFile string) string {
	return strings.Split(path.Base(pathToFile), ".")[0]
}

func matchFileName(name, dir string) bool {
	return !(strings.Contains(name, "__MACOSX") || name == dir+"/")
}
