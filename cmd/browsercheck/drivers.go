package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A browser runs the few WebDriver commands the checks need.
type browser interface {
	pointer() string        // what a person points with: "mouse" or "touch"
	focused() (bool, error) // whether simulated input reaches the page
	focus() error           // brings the window to the front if it is not there
	navigate(url string) error
	script(js string, result any) error
	perform(actions []any) error
	screenshot() (string, error)
	close()
}

var browsers = map[string]func() (browser, error){
	"firefox": startFirefox,
	"safari":  startSafari,
	"ios":     startIOS,
}

type object = map[string]any

// Firefox speaks Marionette, its own protocol over a plain socket, so this
// needs neither geckodriver nor a WebSocket library.
type firefox struct {
	cmd     *exec.Cmd
	exited  chan struct{}
	profile string
	conn    net.Conn
	in      *bufio.Reader
	id      int
}

func startFirefox() (browser, error) {
	path, err := exec.LookPath("firefox")
	if err != nil {
		path = "/Applications/Firefox.app/Contents/MacOS/firefox"
		if _, err := os.Stat(path); err != nil {
			return nil, errors.New("Firefox is not installed")
		}
	}
	profile, err := os.MkdirTemp("", "browsercheck")
	if err != nil {
		return nil, err
	}
	f := &firefox{profile: profile, exited: make(chan struct{})}
	// Port 0 makes Firefox pick a free port and write it to a file.
	prefs := `user_pref("marionette.port", 0);`
	if err := os.WriteFile(filepath.Join(profile, "user.js"), []byte(prefs), 0o600); err != nil {
		f.close()
		return nil, err
	}
	cmd := exec.Command(path, "--headless", "--no-remote", "--marionette", "--profile", profile)
	if err := cmd.Start(); err != nil {
		f.close()
		return nil, err
	}
	f.cmd = cmd
	go func() { cmd.Wait(); close(f.exited) }()
	if err := f.connect(); err != nil {
		f.close()
		return nil, err
	}
	return f, nil
}

func (f *firefox) connect() error {
	var port string
	err := waitFor(30*time.Second, "Firefox to start", func() bool {
		b, _ := os.ReadFile(filepath.Join(f.profile, "MarionetteActivePort"))
		port = strings.TrimSpace(string(b))
		return port != ""
	})
	if err != nil {
		return err
	}
	if f.conn, err = net.Dial("tcp", "127.0.0.1:"+port); err != nil {
		return err
	}
	f.in = bufio.NewReader(f.conn)
	if _, err := f.read(); err != nil { // the greeting
		return err
	}
	return f.call("WebDriver:NewSession", object{}, nil)
}

// read returns one message, which is sent as its length, a colon and JSON.
func (f *firefox) read() ([]byte, error) {
	f.conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	size, err := f.in.ReadString(':')
	if err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(strings.TrimSuffix(size, ":"))
	if err != nil {
		return nil, err
	}
	b := make([]byte, n)
	_, err = io.ReadFull(f.in, b)
	return b, err
}

func (f *firefox) call(name string, params object, result any) error {
	f.id++
	b, err := json.Marshal([]any{0, f.id, name, params})
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(f.conn, "%d:%s", len(b), b); err != nil {
		return err
	}
	if b, err = f.read(); err != nil {
		return err
	}
	var kind, id int
	var failure *struct{ Message string }
	var value json.RawMessage
	if err := json.Unmarshal(b, &[]any{&kind, &id, &failure, &value}); err != nil {
		return err
	}
	if failure != nil {
		return errors.New(failure.Message)
	}
	return unwrap(value, result)
}

func (f *firefox) pointer() string { return "mouse" }

// Firefox runs without a window, so nothing can take its focus.
func (f *firefox) focused() (bool, error) { return true, nil }
func (f *firefox) focus() error           { return nil }

func (f *firefox) navigate(url string) error {
	return f.call("WebDriver:Navigate", object{"url": url}, nil)
}

func (f *firefox) script(js string, result any) error {
	return f.call("WebDriver:ExecuteScript", object{"script": js, "args": []any{}}, result)
}

func (f *firefox) perform(actions []any) error {
	return f.call("WebDriver:PerformActions", object{"actions": actions}, nil)
}

func (f *firefox) screenshot() (png string, err error) {
	err = f.call("WebDriver:TakeScreenshot", object{"full": false}, &png)
	return png, err
}

func (f *firefox) close() {
	if f.conn != nil {
		f.conn.Close()
	}
	if f.cmd != nil {
		f.cmd.Process.Signal(os.Interrupt)
		select {
		case <-f.exited:
		case <-time.After(5 * time.Second):
			f.cmd.Process.Kill()
			<-f.exited
		}
	}
	os.RemoveAll(f.profile)
}

// Safari is driven over HTTP by safaridriver, which comes with macOS.
// It can drive Safari on an iOS simulator too.
type safari struct {
	ios     bool
	cmd     *exec.Cmd
	base    string
	session string
}

func startSafari() (browser, error) {
	s, err := newSafari(object{"browserName": "safari"})
	if err != nil {
		// Safari 27.3 only accepts automation if the driver launched it.
		if exec.Command("pgrep", "-x", "Safari").Run() == nil {
			err = fmt.Errorf("%w (Safari is open: quit it, and run this again)", err)
		}
		return nil, err
	}
	if err := s.call("POST", s.session+"/window/rect", object{"x": 0, "y": 0, "width": 1000, "height": 900}, nil); err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}

// simulator is the name of the iOS simulator to use. Empty means any that is running.
var simulator string

// startIOS names the simulator it wants, since safaridriver may otherwise boot another one.
func startIOS() (browser, error) {
	id, err := runningSimulator(simulator)
	if err != nil {
		return nil, err
	}
	s, err := newSafari(object{"browserName": "safari", "platformName": "iOS",
		"safari:useSimulator": true, "safari:deviceUDID": id})
	if err != nil {
		return nil, fmt.Errorf("%w (Safari on this Mac must be at least as new as the simulator's iOS)", err)
	}
	s.ios = true
	return s, nil
}

func runningSimulator(name string) (id string, err error) {
	out, err := exec.Command("xcrun", "simctl", "list", "devices", "booted", "--json").Output()
	if err != nil {
		return "", fmt.Errorf("cannot list iOS simulators, which needs Xcode: %w", err)
	}
	var list struct {
		Devices map[string][]struct{ UDID, Name string }
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return "", err
	}
	var running []string
	for _, devices := range list.Devices {
		for _, d := range devices {
			if name == "" || d.Name == name {
				id = d.UDID
			}
			running = append(running, d.Name)
		}
	}
	switch {
	case len(running) == 0:
		return "", errors.New("no iOS simulator is running: start one first")
	case id == "":
		return "", fmt.Errorf("%q is not running; these are: %s", name, strings.Join(running, ", "))
	case name == "" && len(running) > 1:
		return "", fmt.Errorf("choose a simulator with -simulator; these are running: %s", strings.Join(running, ", "))
	}
	return id, nil
}

func newSafari(capabilities object) (*safari, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	s := &safari{base: fmt.Sprintf("http://localhost:%d", port)}
	s.cmd = exec.Command("safaridriver", "-p", strconv.Itoa(port))
	if err := s.cmd.Start(); err != nil {
		return nil, err
	}
	err = waitFor(10*time.Second, "safaridriver to start", func() bool {
		return s.call("GET", "/status", nil, nil) == nil
	})
	if err != nil {
		s.close()
		return nil, err
	}
	var session struct{ SessionID string }
	want := object{"capabilities": object{"alwaysMatch": capabilities}}
	if err := s.call("POST", "/session", want, &session); err != nil {
		s.close()
		return nil, err
	}
	s.session = "/session/" + session.SessionID
	return s, nil
}

var client = &http.Client{Timeout: 90 * time.Second}

func (s *safari) call(method, path string, params, result any) error {
	var body io.Reader
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, s.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		var failure struct {
			Value struct{ Error, Message string }
		}
		json.Unmarshal(b, &failure)
		return fmt.Errorf("%s %s", failure.Value.Error, failure.Value.Message)
	}
	return unwrap(b, result)
}

func (s *safari) pointer() string {
	if s.ios {
		return "touch"
	}
	return "mouse"
}

func (s *safari) focused() (focused bool, err error) {
	if s.ios { // one app fills the screen
		return true, nil
	}
	err = s.script("return document.hasFocus()", &focused)
	return focused, err
}

func (s *safari) focus() error {
	if focused, err := s.focused(); err != nil || focused {
		return err
	}
	var window string
	if err := s.call("GET", s.session+"/window", nil, &window); err != nil {
		return err
	}
	if err := s.call("POST", s.session+"/window", object{"handle": window}, nil); err != nil {
		return err
	}
	return waitFor(5*time.Second, "Safari's window to come to the front", func() bool {
		focused, err := s.focused()
		return err == nil && focused
	})
}

func (s *safari) navigate(url string) error {
	return s.call("POST", s.session+"/url", object{"url": url}, nil)
}

func (s *safari) script(js string, result any) error {
	return s.call("POST", s.session+"/execute/sync", object{"script": js, "args": []any{}}, result)
}

func (s *safari) perform(actions []any) error {
	return s.call("POST", s.session+"/actions", object{"actions": actions}, nil)
}

func (s *safari) screenshot() (png string, err error) {
	err = s.call("GET", s.session+"/screenshot", nil, &png)
	return png, err
}

func (s *safari) close() {
	if s.session != "" {
		s.call("DELETE", s.session, nil, nil)
	}
	s.cmd.Process.Kill()
	s.cmd.Wait()
}

// unwrap decodes the "value" that both protocols put their results in.
func unwrap(b []byte, result any) error {
	if result == nil {
		return nil
	}
	return json.Unmarshal(b, &struct{ Value any }{result})
}

func waitFor(limit time.Duration, what string, done func() bool) error {
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if done() {
			return nil
		}
	}
	return fmt.Errorf("gave up waiting for %s", what)
}
