package main

import (
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/joho/godotenv"
	"github.com/wneessen/go-mail"
)

const (
	SIZE = 5
	BASE = "https://cataas.com/"
	BODY = `Did you know that I still believe in you and that I'm still proud of you.
	You keep forgetting but I still love you. Kitty pix for you <33`
)

var endpoints = [SIZE]string{"cat", "cat/says/haiiii?fontSize=50&fontColor=red",
	"cat/says/dont%20kys%20haha%20ur%20so%20hot?fontSize=50&fontColor=pink",
	"cat/says/red?fontSize=50&fontColor=green", "cat/says/KITTY?fontSize=50&fontColor=green"}

func main() {
	// make the api call to get the cat image first
	idx := rand.IntN(SIZE)
	var wg sync.WaitGroup
	wg.Add(1)
	go makeCall(idx, &wg)

	if err := godotenv.Load(); err != nil {
		log.Fatal("env")
	}
	e := os.Getenv("EMAILS")
	emails := strings.Split(e, ",")
	f := os.Getenv("FROM")
	p := os.Getenv("PASS")
	u := os.Getenv("SMTP_USER")

	m := mail.NewMsg()
	if err := m.From(f); err != nil {
		log.Fatal(err)
	}

	if err := m.To(emails...); err != nil {
		log.Fatal(err)
	}
	c, err := mail.NewClient(
		"smtp.gmail.com",
		mail.WithPort(587),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(u),
		mail.WithPassword(p),
		mail.WithTLSPortPolicy(mail.TLSMandatory),
	)
	m.Subject("Hai, its me again")
	wg.Wait()
	m.EmbedFile("cat.jpg")
	htmlBody := fmt.Sprintf(`<p>%s</p><img src="cid:cat.jpg" alt="cat">`, BODY)
	m.SetBodyString(mail.TypeTextHTML, htmlBody)
	if err != nil {
		log.Fatal(err)
	}
	if err := c.DialAndSend(m); err != nil {
		log.Fatal(err)
	}
	// delete the file
	if err = os.Remove("cat.jpg"); err != nil {
		fmt.Printf("whelp")
	}

}

func makeCall(idx int, wg *sync.WaitGroup) {
	defer wg.Done()
	ep := BASE + endpoints[idx]
	resp, err := http.Get(ep)
	if err != nil {
		log.Fatalf("call failed %v", err)
	}
	defer resp.Body.Close()

	out, _ := os.Create("cat.jpg")
	defer out.Close()
	io.Copy(out, resp.Body)
}
