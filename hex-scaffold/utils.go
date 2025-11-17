package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func GetBuild() string {
	file, err := os.ReadFile("/home/siddarth/dev/template/hex-scaffold/build.txt")
	if err != nil {
		panic(err)
	}

	build := strings.Trim(string(file), "\n")
	return build
}

func IncrementBuild() {
	file, err := os.ReadFile("/home/siddarth/dev/template/hex-scaffold/build.txt")
	if err != nil {
		panic(err)
	}

	build := string(file)
	buildParts := strings.Split(build, ".")
	clean := strings.Trim(buildParts[2], "\n")
	num, err := strconv.Atoi(clean)
	if err != nil {
		panic(err)
	}
	buildParts[2] = fmt.Sprintf("%d", num+1)

	err = os.WriteFile("./build.txt", []byte(strings.Join(buildParts, ".")), 0644)
	if err != nil {
		panic(err)
	}
}

func Capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
