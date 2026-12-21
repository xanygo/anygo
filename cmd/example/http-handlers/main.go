//  Copyright(C) 2024 github.com/hidu  All Rights Reserved.
//  Author: hidu <duv123+git@gmail.com>
//  Date: 2024-11-08

package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/xanygo/anygo"
	"github.com/xanygo/anygo/xcache"
	"github.com/xanygo/anygo/xhttp"
	"github.com/xanygo/anygo/xhttp/xhandler"
	"github.com/xanygo/anygo/xsys/xdesktop"
)

var listen = flag.String("l", "127.0.0.1:8080", "listen address")

var setAutoStart = flag.String("auto", "", "set auto start, value=is|set|delete")

func main() {
	flag.Parse()
	onAutoValue(*setAutoStart)

	router := xhttp.NewRouter()

	router.GetFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/etag/index", http.StatusFound)
	})

	r1 := router.Prefix("/etag", (&xhandler.ETag{}).Next)
	r1.GetFunc("/index", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello world"))
	})

	hc := &xhandler.Cache{
		Store: xcache.NewLRU[string, string](1024),
		Key: func(w http.ResponseWriter, r *http.Request) (string, time.Duration) {
			return r.RequestURI, time.Minute
		},
	}
	r2 := router.Prefix("/cache", hc.Next)
	r2.GetFunc("/index", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello world"))
		log.Println("visit cache/index")
	})

	ser := &http.Server{
		Handler: router,
	}

	log.Println("Starting server on:", *listen)
	l, err := net.Listen("tcp4", *listen)
	anygo.Must(err)
	err = ser.Serve(l)
	log.Println("Server exit:", err)
}

func onAutoValue(action string) {
	as := xdesktop.Autostart{
		Name: "demo-http-handlers",
	}
	switch action {
	case "is":
		value, err := as.IsEnabled()
		log.Println("Autostart.IsEnabled=", value, err)
	case "set":
		err := as.Enable()
		log.Println("Autostart.Enable=", err)
	case "delete":
		err := as.Disable()
		log.Println("Autostart.Disable=", err)
	}
}
