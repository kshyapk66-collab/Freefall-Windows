// Freefall — Windows voice + screen agent.
// Windows contribution for Freefall (walidboulanouar/freefall, MIT):
// same name/theme/branding as upstream, instant-command grammar, safety
// gate, dry-run/guide/drive modes, made easy to run on Windows. Keys stay in a local .env, never embedded.
package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed logo.png
var logoPNG []byte

// ---------- settings ----------
type Provider struct {
	ID, Name, EnvKey, Badge, KeyURL, BaseURL, DefaultModel string
	Wired                                                  bool
}

var providers = []Provider{
	{"openrouter", "OpenRouter (sab model ek key se)", "OPENROUTER_API_KEY", "PAID", "https://openrouter.ai/keys", "https://openrouter.ai/api/v1", "anthropic/claude-haiku-5.5", true},
	{"gemini", "Google Gemini", "GEMINI_API_KEY", "FREE TIER", "https://aistudio.google.com/apikey", "https://generativelanguage.googleapis.com/v1beta/openai", "gemini-3.8-flash", true},
	{"groq", "Groq", "GROQ_API_KEY", "FREE TIER", "https://console.groq.com/keys", "https://api.groq.com/openai/v1", "llama-3.3-70b-versatile", true},
	{"openai", "OpenAI", "OPENAI_API_KEY", "PAID", "https://platform.openai.com/api-keys", "https://api.openai.com/v1", "gpt-6.1-terra", true},
	{"anthropic", "Anthropic Claude", "ANTHROPIC_API_KEY", "PAID", "https://console.anthropic.com/settings/keys", "https://api.anthropic.com/v1", "claude-haiku-5.5", true},
	{"local", "Local model (llama.cpp / Ollama, apne PC par)", "", "FREE", "https://ollama.com/download", "http://127.0.0.1:11434/v1", "qwen2.5:7b", true},
}

func dataDir() string {
	if d := os.Getenv("FREEFALL_DATA"); d != "" {
		return d
	}
	base, _ := os.UserConfigDir()
	if base == "" {
		base, _ = os.UserHomeDir()
	}
	return filepath.Join(base, "Freefall")
}
func envPath() string { return filepath.Join(dataDir(), ".env") }

func loadEnv() map[string]string {
	m := map[string]string{}
	b, err := os.ReadFile(envPath())
	if err != nil {
		return m
	}
	for _, line := range strings.Split(string(b), "\n") {
		if i := strings.Index(line, "="); i > 0 {
			m[strings.TrimSpace(line[:i])] = strings.TrimSpace(line[i+1:])
		}
	}
	return m
}
func saveEnv(m map[string]string) error {
	if err := os.MkdirAll(dataDir(), 0o700); err != nil {
		return err
	}
	var sb strings.Builder
	for k, v := range m {
		if v != "" {
			fmt.Fprintf(&sb, "%s=%s\n", k, v)
		}
	}
	return os.WriteFile(envPath(), []byte(sb.String()), 0o600)
}

// ---------- actions ----------
type Action struct {
	Type    string `json:"type"` // click|doubleclick|rightclick|type|key|scroll|open|wait|done
	X       int    `json:"x,omitempty"`
	Y       int    `json:"y,omitempty"`
	Text    string `json:"text,omitempty"`
	Keys    string `json:"keys,omitempty"`
	DY      int    `json:"dy,omitempty"`
	Name    string `json:"name,omitempty"`
	Message string `json:"message,omitempty"`
}

var riskyRe = regexp.MustCompile(`(?i)\b(send|delete|pay|payment|password|otp|buy|purchase|transfer|bhejo|bhej do|mitao|delete karo|payment karo|kharido)\b`)

func safetyGate(task string, acts []Action, confirmed bool) (bool, string) {
	if confirmed {
		return true, ""
	}
	if riskyRe.MatchString(task) {
		return false, "Ye kaam risky lag raha hai (send/delete/pay/password). Confirm karke phir chalao."
	}
	for _, a := range acts {
		if a.Type == "type" && riskyRe.MatchString(a.Text) {
			return false, "Type hone wale text me risky shabd hai. Confirm karo."
		}
		if a.Type == "key" && strings.Contains(strings.ToLower(a.Keys), "delete") {
			return false, "Delete key dabne wali hai. Confirm karo."
		}
	}
	return true, ""
}

// ---------- instant commands (no model, EN + Hinglish) ----------
func instant(task string) ([]Action, bool) {
	t := strings.ToLower(strings.TrimSpace(task))
	t = strings.TrimSuffix(t, ".")
	num := 3
	if m := regexp.MustCompile(`(\d+)`).FindString(t); m != "" {
		if n, err := strconv.Atoi(m); err == nil && n > 0 && n <= 30 {
			num = n
		}
	}
	switch {
	case regexp.MustCompile(`^(scroll down|neeche scroll|scroll karo neeche|niche karo)`).MatchString(t):
		return []Action{{Type: "scroll", DY: -120 * num}}, true
	case regexp.MustCompile(`^(scroll up|upar scroll|scroll karo upar)`).MatchString(t):
		return []Action{{Type: "scroll", DY: 120 * num}}, true
	case t == "click" || t == "click karo" || t == "dabao":
		return []Action{{Type: "click"}}, true
	case t == "double click" || t == "double click karo":
		return []Action{{Type: "doubleclick"}}, true
	case t == "right click" || t == "right click karo":
		return []Action{{Type: "rightclick"}}, true
	case t == "next tab" || t == "agla tab":
		return []Action{{Type: "key", Keys: "ctrl+tab"}}, true
	case t == "previous tab" || t == "pichla tab":
		return []Action{{Type: "key", Keys: "ctrl+shift+tab"}}, true
	case t == "zoom in" || t == "bada karo":
		return []Action{{Type: "key", Keys: "ctrl++"}}, true
	case t == "zoom out" || t == "chhota karo":
		return []Action{{Type: "key", Keys: "ctrl+-"}}, true
	case t == "go back" || t == "wapas" || t == "peeche jao":
		return []Action{{Type: "key", Keys: "alt+left"}}, true
	case t == "reload" || t == "refresh karo":
		return []Action{{Type: "key", Keys: "ctrl+r"}}, true
	case t == "new tab" || t == "naya tab":
		return []Action{{Type: "key", Keys: "ctrl+t"}}, true
	case t == "undo" || t == "wapas karo":
		return []Action{{Type: "key", Keys: "ctrl+z"}}, true
	case strings.HasPrefix(t, "type "):
		return []Action{{Type: "type", Text: strings.TrimSpace(task[5:])}}, true
	case strings.HasPrefix(t, "likho "):
		return []Action{{Type: "type", Text: strings.TrimSpace(task[6:])}}, true
	case strings.HasPrefix(t, "press "):
		return []Action{{Type: "key", Keys: strings.TrimSpace(t[6:])}}, true
	case strings.HasPrefix(t, "open ") && len(strings.Fields(t)) <= 4:
		return []Action{{Type: "open", Name: strings.TrimSpace(task[5:])}}, true
	case strings.HasPrefix(t, "kholo ") && len(strings.Fields(t)) <= 4:
		return []Action{{Type: "open", Name: strings.TrimSpace(task[6:])}}, true
	}
	return nil, false
}

// ---------- executor (Windows via PowerShell/user32; other OS = log only) ----------
var execMu sync.Mutex

func runPS(script string) error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("executor sirf Windows par chalta hai (ye %s hai)", runtime.GOOS)
	}
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

const psMouse = `Add-Type -TypeDefinition 'using System;using System.Runtime.InteropServices;public class M{[DllImport("user32.dll")]public static extern bool SetCursorPos(int x,int y);[DllImport("user32.dll")]public static extern void mouse_event(uint f,int x,int y,int d,int e);}'`

func execute(a Action) error {
	execMu.Lock()
	defer execMu.Unlock()
	switch a.Type {
	case "click", "doubleclick", "rightclick":
		move := ""
		if a.X > 0 || a.Y > 0 {
			move = fmt.Sprintf("[M]::SetCursorPos(%d,%d);Start-Sleep -Milliseconds 150;", a.X, a.Y)
		}
		btn := "[M]::mouse_event(2,0,0,0,0);[M]::mouse_event(4,0,0,0,0);"
		if a.Type == "rightclick" {
			btn = "[M]::mouse_event(8,0,0,0,0);[M]::mouse_event(16,0,0,0,0);"
		}
		if a.Type == "doubleclick" {
			btn += btn
		}
		return runPS(psMouse + ";" + move + btn)
	case "scroll":
		return runPS(fmt.Sprintf("%s;[M]::mouse_event(2048,0,0,%d,0)", psMouse, a.DY))
	case "type":
		esc := strings.ReplaceAll(a.Text, "'", "''")
		return runPS(fmt.Sprintf("Add-Type -AssemblyName System.Windows.Forms;[System.Windows.Forms.SendKeys]::SendWait('%s')",
			strings.NewReplacer("+", "{+}", "^", "{^}", "%", "{%}", "~", "{~}", "(", "{(}", ")", "{)}", "[", "{[}", "]", "{]}", "{", "{{}", "}", "{}}").Replace(esc)))
	case "key":
		return runPS(fmt.Sprintf("Add-Type -AssemblyName System.Windows.Forms;[System.Windows.Forms.SendKeys]::SendWait('%s')", sendKeys(a.Keys)))
	case "open":
		if runtime.GOOS != "windows" {
			return fmt.Errorf("open sirf Windows par")
		}
		return exec.Command("cmd", "/c", "start", "", a.Name).Start()
	case "wait":
		time.Sleep(time.Second)
		return nil
	case "done":
		return nil
	}
	return fmt.Errorf("unknown action %s", a.Type)
}

func sendKeys(combo string) string {
	parts := strings.Split(strings.ToLower(combo), "+")
	mods, key := "", ""
	for _, p := range parts {
		switch strings.TrimSpace(p) {
		case "ctrl", "control":
			mods += "^"
		case "alt":
			mods += "%"
		case "shift":
			mods += "+"
		case "enter":
			key = "{ENTER}"
		case "tab":
			key = "{TAB}"
		case "esc", "escape":
			key = "{ESC}"
		case "left":
			key = "{LEFT}"
		case "right":
			key = "{RIGHT}"
		case "up":
			key = "{UP}"
		case "down":
			key = "{DOWN}"
		case "delete", "del":
			key = "{DELETE}"
		case "backspace":
			key = "{BACKSPACE}"
		case "space":
			key = " "
		default:
			key = strings.TrimSpace(p)
		}
	}
	return mods + key
}

func screenshotB64() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	p := filepath.Join(os.TempDir(), "freefall-shot.png")
	script := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms,System.Drawing;$b=[System.Windows.Forms.SystemInformation]::VirtualScreen;$bmp=New-Object System.Drawing.Bitmap($b.Width,$b.Height);$g=[System.Drawing.Graphics]::FromImage($bmp);$g.CopyFromScreen($b.X,$b.Y,0,0,$bmp.Size);$bmp.Save('%s')`, p)
	if err := runPS(script); err != nil {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

// ---------- planner (OpenAI-compatible chat completions) ----------
func plan(task, providerID, model string) ([]Action, string, error) {
	var prov Provider
	for _, p := range providers {
		if p.ID == providerID {
			prov = p
		}
	}
	if prov.ID == "" {
		prov = providers[0]
	}
	if model == "" {
		model = prov.DefaultModel
	}
	env := loadEnv()
	key := ""
	if prov.EnvKey != "" {
		key = env[prov.EnvKey]
		if key == "" {
			return nil, "", fmt.Errorf("%s ki API key Settings me dalo pehle (key sirf tumhare PC par rehti hai)", prov.Name)
		}
	}
	sys := `You are a Windows computer-use agent. Reply ONLY with JSON: {"actions":[{"type":"click","x":100,"y":200},{"type":"type","text":"hi"},{"type":"key","keys":"ctrl+t"},{"type":"scroll","dy":-360},{"type":"open","name":"notepad"},{"type":"wait"},{"type":"done","message":"ho gaya"}]}. Coordinates are screen pixels from the screenshot. Keep actions minimal and safe. Never enter passwords or make payments.`
	content := []map[string]any{{"type": "text", "text": "Task: " + task}}
	if shot := screenshotB64(); shot != "" {
		content = append(content, map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/png;base64," + shot}})
	}
	body, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []map[string]any{
			{"role": "system", "content": sys},
			{"role": "user", "content": content},
		},
	})
	req, _ := http.NewRequest("POST", prov.BaseURL+"/chat/completions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("model API %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}
	var out struct {
		Choices []struct {
			Message struct{ Content string } `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return nil, "", fmt.Errorf("model jawab samajh nahi aaya")
	}
	text := out.Choices[0].Message.Content
	i, j := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if i < 0 || j <= i {
		return nil, text, fmt.Errorf("model ne JSON actions nahi diye")
	}
	var parsed struct {
		Actions []Action `json:"actions"`
	}
	if err := json.Unmarshal([]byte(text[i:j+1]), &parsed); err != nil {
		return nil, text, err
	}
	return parsed.Actions, text, nil
}
func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// ---------- HTTP API + UI ----------
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, uiHTML)
	})
	mux.HandleFunc("/logo.png", func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Type", "image/png"); w.Write(logoPNG) })
	mux.HandleFunc("/api/providers", func(w http.ResponseWriter, r *http.Request) {
		env := loadEnv()
		type row struct {
			Provider
			HasKey bool `json:"hasKey"`
		}
		rows := []row{}
		for _, p := range providers {
			rows = append(rows, row{p, p.EnvKey == "" || env[p.EnvKey] != ""})
		}
		json.NewEncoder(w).Encode(rows)
	})
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		json.NewDecoder(r.Body).Decode(&in)
		env := loadEnv()
		for _, p := range providers {
			if p.EnvKey != "" {
				if v, ok := in[p.EnvKey]; ok && v != "" && v != "********" {
					env[p.EnvKey] = v
				}
			}
		}
		if err := saveEnv(env); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		io.WriteString(w, `{"ok":true}`)
	})
	mux.HandleFunc("/api/command", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Task, Mode, Provider, Model string
			Confirmed                   bool
		}
		json.NewDecoder(r.Body).Decode(&in)
		if ok, why := safetyGate(in.Task, nil, in.Confirmed); !ok {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "needsConfirm": true, "error": why})
			return
		}
		acts, isInstant := instant(in.Task)
		source := "instant (bina model, free)"
		if !isInstant {
			var err error
			acts, _, err = plan(in.Task, in.Provider, in.Model)
			if err != nil {
				json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
				return
			}
			source = "model"
		}
		if ok, why := safetyGate(in.Task, acts, in.Confirmed); !ok {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "needsConfirm": true, "error": why, "actions": acts, "source": source})
			return
		}
		results := []string{}
		for _, a := range acts {
			desc := fmt.Sprintf("%s %+v", a.Type, a)
			if in.Mode == "dry" {
				results = append(results, "DRY-RUN: "+desc)
			} else if in.Mode == "guide" {
				results = append(results, "GUIDE: ye karna hai -> "+desc)
			} else {
				if err := execute(a); err != nil {
					results = append(results, "FAIL "+desc+": "+err.Error())
				} else {
					results = append(results, "OK "+desc)
				}
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "source": source, "actions": acts, "results": results})
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Println("Freefall chal raha hai:", url)
	go openWindow(url)
	http.Serve(ln, mux)
}

func openWindow(url string) {
	if os.Getenv("FREEFALL_NO_WINDOW") == "1" {
		return
	}
	time.Sleep(300 * time.Millisecond)
	if runtime.GOOS == "windows" {
		for _, exe := range []string{
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		} {
			if _, err := os.Stat(exe); err == nil {
				exec.Command(exe, "--app="+url, "--window-size=980,760").Start()
				return
			}
		}
		exec.Command("cmd", "/c", "start", "", url).Start()
		return
	}
	exec.Command("xdg-open", url).Start()
}
