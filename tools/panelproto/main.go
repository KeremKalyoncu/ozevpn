// Command panelproto is a throwaway prototype of a native Win32 control panel. It exists to
// compare its memory, accessibility and effort with the Edge panel; the app does not ship it.
//
//	go run ./tools/panelproto -fake                 serve the real API with a stand-in tunnel
//	go run ./tools/panelproto -url http://127.0.0.1:7799
//
// It needs no administrator rights and changes no network setting by itself.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"
)

const fakeAddr = "127.0.0.1:7799"

func main() {
	fake := flag.Bool("fake", false, "serve the panel API with a stand-in tunnel instead of opening the window")
	url := flag.String("url", "http://"+fakeAddr, "API address")
	lang := flag.String("lang", "tr", "tr or en")
	light := flag.Bool("light", false, "light theme")
	flag.Parse()
	if *fake {
		log.Printf("fake panel API: http://%s/", fakeAddr)
		srv := &http.Server{Addr: fakeAddr, Handler: fakeAPI(fakeAddr), ReadHeaderTimeout: 5 * time.Second}
		log.Fatal(srv.ListenAndServe())
	}
	p, err := newPanel(*url, *lang, !*light)
	if err != nil {
		log.Fatal(err)
	}
	p.run()
}
