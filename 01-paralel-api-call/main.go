package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)
func fetch(url string) (string, error) {
	resp, err := http.Get(url)
	
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return string(body), nil
}

func main() {
	// fmt.Println("Hello, World!")
	// url :="https://jsonplaceholder.typicode.com/users"

	// resp, err := http.Get(url)

	// if err != nil {
	// 	fmt.Println("Xəta:", err)
	// 	return
	// }

	// defer resp.Body.Close()

	// body, err := io.ReadAll(resp.Body)
	
	// if err != nil {
	// 	fmt.Println("Oxuma xətası:", err)
	// 	return
	// }

	// fmt.Println(string(body))
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()


	url1 := "https://jsonplaceholder.typicode.com/users"
	url2 := "https://jsonplaceholder.typicode.com/posts"

	for {
		<-ticker.C 

		fmt.Println("---- Yeni dövr başladı ----")
	  	var wg sync.WaitGroup

wg.Add(2)

userChan := make(chan string)

go func() {
	defer wg.Done()
	body, err := fetch(url1)
	if err != nil {
		fmt.Println("Xəta:", err)
		return
	}
	userChan <- body
	fmt.Println(string(body))
}()

go func() {
	defer wg.Done()
	body, err := fetch(url2)
	if err != nil {
		fmt.Println("Xəta:", err)
		return
	}
	fmt.Println(string(body))
}()

wg.Wait()
}
}