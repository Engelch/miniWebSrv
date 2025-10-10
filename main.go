// Copyright (c) 2019 engel-ch@outlook.com

// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:

// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.

// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// ================================================================
// miniWebSrv :- simplistic web-server for debugging purposes.

package main

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"

	ce "github.com/engelch/debugerrorce/v3"
	"github.com/urfave/cli/v3"
)

var maxBody uint = 3000 // default max body length: 4K
var listeningPort uint
var appVersion string

func requestHandler(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, "Hello miniLogSrv version "+appVersion+" at "+time.Now().UTC().Format(time.RFC3339)+"\r\n")
	io.WriteString(w, fmt.Sprintf("Method: %s\r\n", r.Method))
	io.WriteString(w, fmt.Sprintf("Protocol: %s\r\n", r.Proto))
	io.WriteString(w, fmt.Sprintf("URL.Path: %s\r\n", r.URL.Path))
	io.WriteString(w, fmt.Sprintf("Host: %s\r\n", r.Host))
	io.WriteString(w, fmt.Sprintf("Headers:\r\n"))
	for k, v := range r.Header {
		io.WriteString(w, fmt.Sprintf("    %20s %s\r\n", k, strings.Join(v, " | ")))
	}
	io.WriteString(w, fmt.Sprintf("TrailingHeader: %s\r\n", r.Trailer))
	io.WriteString(w, fmt.Sprintf("RemoteAddr: %s\r\n", r.RemoteAddr))
	io.WriteString(w, fmt.Sprintf("RequestURI: %s\r\n", r.RequestURI))
	io.WriteString(w, fmt.Sprintf("Content-Length: %d\r\n", r.ContentLength))
	io.WriteString(w, fmt.Sprintf("Form: %v\r\n", r.Form))
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading body: %v", err)
		http.Error(w, "can't read body", http.StatusBadRequest)
		return
	}
	if len(body) > 3000 {
		fmt.Fprintln(os.Stderr, "Error body too large")
		http.Error(w, "body too large", http.StatusForbidden)
		return
	}
	text := strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, string(body))
	io.WriteString(w, fmt.Sprintf("body length (converted): %d\r\n", len(text)))
	io.WriteString(w, "Body: vvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvv\r\n")
	io.WriteString(w, text+"\r\n")
	io.WriteString(w, "Body: ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^\r\n")
	fmt.Printf("request from %s type %s with URL %s at %s\n", r.RemoteAddr, r.Method, r.RequestURI, time.Now().UTC().Format(time.RFC3339))
}

// evaluateDebug evaluates command line arguments
func evaluateDebug(c *cli.Command) {
	if c.Bool("debug") {
		ce.CondDebugSet(true)
	}
	ce.CondDebugln("Debug is enabled.")
}

// evaluatePortNumber evaluates command line arguments
func evaluatePortNumber() {
	if listeningPort == 0 || listeningPort >= 65536 {
		ce.ErrorExit(11, "Listening port not in allowed range:"+fmt.Sprintf("%d", listeningPort))
	}
	ce.CondDebugln("Listing port number is: " + fmt.Sprintf("%d", listeningPort))
}

// evaluateArgs does the CLI argument and option validation
func evaluateArgs(c *cli.Command) {
	if c == nil {
		ce.ErrorExit(10, "apd structure is empty.")
	}
	evaluateDebug(c)
	evaluatePortNumber()
}

// commandLineOptions just separates the definition of command line options ==> creating a shorter main
func commandLineOptions() []cli.Flag {
	return []cli.Flag{
		&cli.UintFlag{
			Name:        "maxbody",
			Aliases:     []string{"b"},
			Usage:       "maximum body length",
			Destination: &maxBody,
			Value:       3000,
			Sources:     cli.EnvVars("APP_MAX_BOXY"),
		},
		&cli.UintFlag{
			Name:        "port",
			Aliases:     []string{"p"},
			Usage:       "port number to listen to. Range: [1..65535]",
			Value:       8080,
			Destination: &listeningPort,
			Sources:     cli.EnvVars("APP_PORT"),
		},
		&cli.StringFlag{
			Name:    "ipAddress",
			Aliases: []string{"l"},
			Usage:   "IP address to listen to",
			Value:   "0.0.0.0",
		},
		&cli.BoolFlag{
			Name:    "debug",
			Aliases: []string{"D"},
			Value:   false,
			Usage:   "debug mode",
		},
	}
}

func main() {
	var err error
	app := cli.Command{}
	app.Flags = commandLineOptions()
	app.Name = "miniLogSvc"
	app.Version = "1.4.0" // semantic versioning
	appVersion = app.Version
	app.Usage = "Web Server for testing."
	app.Action = func(ctx context.Context, c *cli.Command) error {
		evaluateArgs(c) // exits the app in case of error
		_listener := c.String("ipAddress") + ":" + fmt.Sprintf("%d", listeningPort)
		fmt.Fprintf(os.Stderr, app.Name+"::version:"+app.Version+"::max body length::%d::service starting at "+time.Now().Format(time.RFC3339)+"::"+_listener+"\n", maxBody)
		// enable the server
		http.HandleFunc("/", requestHandler)
		return http.ListenAndServe(_listener, nil)
	}
	err = app.Run(context.Background(), os.Args)
	if err != nil {
		ce.ErrorExit(99, "Error from app:"+err.Error())
	}
}
