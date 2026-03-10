package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/http/cookiejar"
)

func main() {
	jar, err := cookiejar.New(nil)
	if err != nil {
		log.Fatal("Error creating cookie jar:", err)
	}

	client := &http.Client{Jar: jar}

	loginURL := "http://127.0.0.1:8088/manager?action=login&username=gouser&secret=gouserpass"
	resp, err := client.Get(loginURL)
	if err != nil {
		log.Fatal("Login request error:", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Println("Login response:")
	fmt.Println(string(body))

	pingURL := "http://127.0.0.1:8088/manager?action=Ping"
	pingResp, err := client.Get(pingURL)
	if err != nil {
		log.Fatal("Ping request error:", err)
	}
	defer pingResp.Body.Close()

	pingBody, _ := ioutil.ReadAll(pingResp.Body)
	fmt.Println("\nPing response:")
	fmt.Println(string(pingBody))
}
