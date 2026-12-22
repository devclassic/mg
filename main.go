package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
)

type Native struct{}

func (*Native) Hello(name string) string {
	return fmt.Sprintf("hello, %s", name)
}

var Fuck = mygo.NewEvent[any]("fuck")

func main() {
	mygo.Bind(&Native{})

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:    "测试窗口",
			Width:    640,
			Height:   480,
			StateKey: "main",
			Hidden:   true,
			URL:      "/",
		})

		go func() {
			i := 0
			for range time.Tick(time.Second) {
				Fuck.Emit(win, i)
				i++
			}
		}()

		win.OnReadyToShow(win.Show)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
