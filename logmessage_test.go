package logthing

import (
	"bytes"
	"log"
	"regexp"
	"slices"
	"testing"
)

func TestIncludeCaller(t *testing.T) {
	original := config
	t.Cleanup(func() { config = original })

	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"", true},
		{"false", false},
		{"invalid", true},
		{"0", false},
		{"true", true},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("LOGTHING_INCLUDE_CALLER", tc.value)
			initConfig()
			if got := ConfigIncludeCaller(); got != tc.want {
				t.Fatalf("ConfigIncludeCaller() = %t, want %t", got, tc.want)
			}
			msg := NewLogMsg("forwarded", WithWhitelistFlag())
			got := msg.Infof("line %d", 1).Warning("two\nthree", "four").Output()
			if !tc.want {
				if !slices.Equal(got, []string{"line 1", "two", "three", "four"}) {
					t.Errorf("output without caller = %q", got)
				}
				return
			}
			prefix := regexp.MustCompile(`^\[logmessage_test\.go:[0-9]+\]:`)
			if len(got) != 5 || !prefix.MatchString(got[0]) || !prefix.MatchString(got[1]) ||
				prefix.ReplaceAllString(got[0], "") != " line 1" ||
				prefix.ReplaceAllString(got[1], "") != "" ||
				!slices.Equal(got[2:], []string{"  two", "  three", "  four"}) {
				t.Errorf("output with caller = %q", got)
			}
		})
	}
}

func TestPrintWithoutCaller(t *testing.T) {
	originalConfig, originalInfo := config, Info
	t.Cleanup(func() { config, Info = originalConfig, originalInfo })
	t.Setenv("LOGTHING_INCLUDE_CALLER", "false")
	t.Setenv("LOGTHING_PRINT_PROPERTIES", "service")
	initConfig()

	var buf bytes.Buffer
	Info = log.New(&buf, "", 0)
	msg := NewLogMsg("forwarded", WithWhitelistFlag()).Info("payload")
	printLogMsg(1, msg.msgData())
	if got := buf.String(); got != "payload\n" {
		t.Errorf("plain output = %q", got)
	}
	buf.Reset()
	msg.SetProperty("service", "worker")
	printLogMsg(1, msg.msgData())
	if got := buf.String(); got != "payload ([service:worker])\n" {
		t.Errorf("output with property = %q", got)
	}
}
