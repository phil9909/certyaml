package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	count := 64

	file, err := os.Create("precomputed_rsa.go")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	_, err = fmt.Fprintf(file, "package certyaml\n\nvar precomputed = [%d]string{\n", count)
	if err != nil {
		panic(err)
	}

	for range count {
		key, err := rsa.GenerateKey(rand.Reader, 4096)
		if err != nil {
			panic(err)
		}

		data, err := json.Marshal(key)
		if err != nil {
			panic(err)
		}

		_, err = fmt.Fprintf(file, "\t`%s`,\n", string(data))
		if err != nil {
			panic(err)
		}
	}

	_, err = file.WriteString("}\n")
	if err != nil {
		panic(err)
	}
}
