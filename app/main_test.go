package main

import "testing"

func TestInstant(t *testing.T) {
	cases := map[string]string{
		"scroll down": "scroll", "upar scroll": "scroll", "click karo": "click",
		"next tab": "key", "kholo notepad": "open", "likho hello boss": "type",
		"zoom in": "key", "wapas": "key",
	}
	for in, want := range cases {
		acts, ok := instant(in)
		if !ok || len(acts) == 0 || acts[0].Type != want {
			t.Errorf("%q -> %v ok=%v, want %s", in, acts, ok, want)
		}
	}
	if _, ok := instant("Chrome me YouTube kholo aur BGMI search karo"); ok {
		t.Error("lamba task instant nahi hona chahiye, model par jana chahiye")
	}
}
func TestSafety(t *testing.T) {
	if ok, _ := safetyGate("ye message send karo", nil, false); ok {
		t.Error("send par confirm mangna chahiye")
	}
	if ok, _ := safetyGate("scroll down", []Action{{Type: "scroll", DY: -360}}, false); !ok {
		t.Error("scroll safe hai")
	}
	if ok, _ := safetyGate("send karo", nil, true); !ok {
		t.Error("confirm ke baad chalana chahiye")
	}
}
func TestSettingsRoundTrip(t *testing.T) {
	t.Setenv("FREEFALL_DATA", t.TempDir())
	if err := saveEnv(map[string]string{"OPENROUTER_API_KEY": "dummy-test"}); err != nil {
		t.Fatal(err)
	}
	if loadEnv()["OPENROUTER_API_KEY"] != "dummy-test" {
		t.Error("env round trip fail")
	}
}
func TestSendKeys(t *testing.T) {
	if sendKeys("ctrl+tab") != "^{TAB}" || sendKeys("alt+left") != "%{LEFT}" {
		t.Error(sendKeys("ctrl+tab"), sendKeys("alt+left"))
	}
}
