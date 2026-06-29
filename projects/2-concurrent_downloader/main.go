package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)


func DownloadFile(url string, destination string) error {

	out, err := os.Create(destination)

	if err != nil {
		return err
	}

	defer out.Close()

	fmt.Println("Downloading", url)

	start := time.Now()

	resp, err := http.Get(url)

	if err != nil {
		return err
	}

	defer resp.Body.Close()


	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}


	_, err = io.Copy(out, resp.Body)

	if err != nil {
		return err
	}


	fmt.Println("Done:", time.Since(start))

	return nil
}

func SequencialDownloader(urls []string, destination string) error {

	if err := os.Mkdir(destination, 0755); err != nil {

		return err

	}

	start := time.Now()


	for _, url := range urls {
		if err := DownloadFile(url, destination); err != nil{
			continue
		}
	}

	fmt.Println("All Dowloads Done in:", time.Since(start))

	return nil

}


func main (){

	err := DownloadFile("https://file-examples.com/wp-content/storage/2017/02/file-sample_100kB.doc", "./file.doc")

	fmt.Println( err)


}