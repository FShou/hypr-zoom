package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fogleman/ease"
)

type EasingFunction func(t float64) float64
type InterpolatorFunc func(s, e, t float64) float64

type ZoomRequest struct {
	Target       string  `json:"target"`
	Duration     int     `json:"duration"`
	Steps        int     `json:"steps"`
	Easing       string  `json:"easing"`
	EasingOut    string  `json:"easingOut"`
	Interpolator string  `json:"interpolator"`
	Force        bool    `json:"force"`
	MinZoom      float64 `json:"minZoom"`
	MaxZoom      float64 `json:"maxZoom"`
}

type AnimationState struct {
	mu            sync.Mutex
	currentZoom   float64
	targetZoom    float64
	animating     bool
	startTime     time.Time
	duration      time.Duration
	easingFunc    EasingFunction
	interpFunc    InterpolatorFunc
	startValue    float64
	cancelChan    chan bool
	pendingTarget *float64
}

var (
	socketPath = filepath.Join(os.TempDir(), "hypr-zoom.sock")
	state      = &AnimationState{}
)

func lerp(start, end, t float64) float64 {
	return start + t*(end-start)
}

func logInterp(start, end, t float64) float64 {
	if t == 0 {
		return start
	}
	return start + (end-start)*(math.Log(t+1)/math.Log(2))
}

func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// Execute a shell command and return its output as a string
func executeCommand(command string) (string, error) {
	output, err := exec.Command("bash", "-c", command).Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func getCurrentZoom() (float64, error) {
	output, err := executeCommand("hyprctl getoption cursor:zoom_factor | grep 'float:' | awk '{print $2}' | tr -d '[:space:]'")
	if err != nil {
		return 1.0, err
	}
	zoom, err := strconv.ParseFloat(strings.TrimSpace(output), 64)
	if err != nil {
		return 1.0, err
	}
	return zoom, nil
}

func setZoom(value float64) {
	_ = exec.Command("hyprctl", "keyword", "cursor:zoom_factor", fmt.Sprintf("%f", value)).Run()
}

func getEasingFunctions() map[string]EasingFunction {
	return map[string]EasingFunction{
		"Linear":      ease.Linear,
		"InQuad":      ease.InQuad,
		"OutQuad":     ease.OutQuad,
		"InOutQuad":   ease.InOutQuad,
		"InCubic":     ease.InCubic,
		"OutCubic":    ease.OutCubic,
		"InOutCubic":  ease.InOutCubic,
		"InQuart":     ease.InQuart,
		"OutQuart":    ease.OutQuart,
		"InOutQuart":  ease.InOutQuart,
		"InQuint":     ease.InQuint,
		"OutQuint":    ease.OutQuint,
		"InOutQuint":  ease.InOutQuint,
		"InSine":      ease.InSine,
		"OutSine":     ease.OutSine,
		"InOutSine":   ease.InOutSine,
		"InExpo":      ease.InExpo,
		"OutExpo":     ease.OutExpo,
		"InOutExpo":   ease.InOutExpo,
		"InCirc":      ease.InCirc,
		"OutCirc":     ease.OutCirc,
		"InOutCirc":   ease.InOutCirc,
		// "InElastic": ease.InElastic,
		// "OutElastic": ease.OutElastic,
		// "InOutElastic": ease.InOutElastic,
		"InBack":      ease.InBack,
		"OutBack":     ease.OutBack,
		"InOutBack":   ease.InOutBack,
		"InBounce":    ease.InBounce,
		"OutBounce":   ease.OutBounce,
		"InOutBounce": ease.InOutBounce,
		"InSquare":    ease.InSquare,
		"OutSquare":   ease.OutSquare,
		"InOutSquare": ease.InOutSquare,
	}
}

func getInterpolatorFunctions() map[string]InterpolatorFunc {
	return map[string]InterpolatorFunc{
		"Log":    logInterp,
		"Linear": lerp,
	}
}

func (s *AnimationState) animate() {
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-s.cancelChan:
			return
		case <-ticker.C:
			s.mu.Lock()
			if !s.animating {
				s.mu.Unlock()
				continue
			}

			elapsed := time.Since(s.startTime).Seconds()
			progress := elapsed / s.duration.Seconds()

			if progress >= 1.0 {
				s.currentZoom = s.targetZoom
				setZoom(s.currentZoom)
				s.animating = false
				
				if s.pendingTarget != nil {
					newTarget := *s.pendingTarget
					s.pendingTarget = nil
					s.startAnimation(newTarget)
				}
				s.mu.Unlock()
				continue
			}

			easedProgress := s.easingFunc(progress)
			interpolatedValue := s.interpFunc(s.startValue, s.targetZoom, easedProgress)
			s.currentZoom = interpolatedValue
			setZoom(s.currentZoom)
			s.mu.Unlock()
		}
	}
}

func (s *AnimationState) startAnimation(target float64) {
	s.targetZoom = target
	s.startValue = s.currentZoom
	s.startTime = time.Now()
	s.animating = true
}

func (s *AnimationState) processRequest(req ZoomRequest) {
	s.mu.Lock()
	defer s.mu.Unlock()

	easingFuncs := getEasingFunctions()
	interpFuncs := getInterpolatorFunctions()

	s.easingFunc = easingFuncs[req.Easing]
	if s.easingFunc == nil {
		s.easingFunc = easingFuncs["InOutExpo"]
	}

	s.interpFunc = interpFuncs[req.Interpolator]
	if s.interpFunc == nil {
		s.interpFunc = interpFuncs["Log"]
	}

	s.duration = time.Duration(req.Duration) * time.Millisecond

	var targetZoom float64
	baseZoom := s.currentZoom
	if s.animating && s.pendingTarget != nil {
		baseZoom = *s.pendingTarget
	} else if s.animating {
		baseZoom = s.targetZoom
	}

	if strings.HasPrefix(req.Target, "+") || strings.HasPrefix(req.Target, "-") {
		relativeValue, _ := strconv.ParseFloat(req.Target, 64)
		targetZoom = clamp(baseZoom+relativeValue, req.MinZoom, req.MaxZoom)
	} else {
		targetZoom, _ = strconv.ParseFloat(req.Target, 64)
		targetZoom = clamp(targetZoom, req.MinZoom, req.MaxZoom)
	}

	if !req.Force && !strings.HasPrefix(req.Target, "+") && !strings.HasPrefix(req.Target, "-") {
		if s.currentZoom > 1 {
			targetZoom = 1.0
			if req.EasingOut != "" && easingFuncs[req.EasingOut] != nil {
				s.easingFunc = easingFuncs[req.EasingOut]
			}
		}
	}

	if s.animating {
		elapsed := time.Since(s.startTime).Seconds()
		progress := elapsed / s.duration.Seconds()
		
		if progress < 0.8 {
			s.pendingTarget = &targetZoom
		} else {
			s.startAnimation(targetZoom)
		}
	} else {
		s.startAnimation(targetZoom)
	}
}

func runDaemon() {
	os.Remove(socketPath)
	
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		fmt.Printf("Failed to create socket: %v\n", err)
		return
	}
	defer listener.Close()
	defer os.Remove(socketPath)

	zoom, _ := getCurrentZoom()
	state.currentZoom = zoom
	state.cancelChan = make(chan bool)

	go state.animate()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		close(state.cancelChan)
		os.Remove(socketPath)
		os.Exit(0)
	}()

	fmt.Println("Hypr-zoom daemon started")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		go func(c net.Conn) {
			defer c.Close()
			decoder := json.NewDecoder(c)
			var req ZoomRequest
			if err := decoder.Decode(&req); err == nil {
				state.processRequest(req)
			}
		}(conn)
	}
}

func sendRequest(req ZoomRequest) error {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return err
	}
	defer conn.Close()

	encoder := json.NewEncoder(conn)
	return encoder.Encode(req)
}

func tryStartDaemon() {
	if _, err := os.Stat(socketPath); os.IsNotExist(err) {
		cmd := exec.Command(os.Args[0], "--daemon")
		cmd.Start()
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	daemon := flag.Bool("daemon", false, "Run in daemon mode")
	duration := flag.Int("duration", 200, "Duration of the animation in milliseconds")
	steps := flag.Int("steps", 50, "Number of steps in the animation")
	easing := flag.String("easing", "InOutExpo", "Easing function to use")
	easingOut := flag.String("easingOut", "", "Easing function to use for zoom-out")
	targetStr := flag.String("target", "2.0", "Zoom Target (absolute or relative with +/-)")
	interpolator := flag.String("interp", "Log", "Animation interpolator function")
	force := flag.Bool("force", false, "Force target parameter")
	minZoom := flag.Float64("min", 1.0, "Minimum zoom factor")
	maxZoom := flag.Float64("max", 10.0, "Maximum zoom factor")
	killDaemon := flag.Bool("kill", false, "Kill the daemon")
	flag.Parse()

	if *killDaemon {
		if _, err := os.Stat(socketPath); err == nil {
			conn, err := net.Dial("unix", socketPath)
			if err == nil {
				conn.Close()
			}
			os.Remove(socketPath)
			fmt.Println("Daemon killed")
		}
		return
	}

	if *daemon {
		runDaemon()
		return
	}

	tryStartDaemon()

	req := ZoomRequest{
		Target:       *targetStr,
		Duration:     *duration,
		Steps:        *steps,
		Easing:       *easing,
		EasingOut:    *easingOut,
		Interpolator: *interpolator,
		Force:        *force,
		MinZoom:      *minZoom,
		MaxZoom:      *maxZoom,
	}

	if err := sendRequest(req); err != nil {
		zoom, _ := getCurrentZoom()
		state := &AnimationState{
			currentZoom: zoom,
			cancelChan:  make(chan bool),
		}
		state.processRequest(req)
		go state.animate()
		time.Sleep(time.Duration(req.Duration) * time.Millisecond)
	}
}
