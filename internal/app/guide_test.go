package app

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGuideBodyShape(t *testing.T) {
	var root map[string]any
	if err := json.Unmarshal(guideBody(), &root); err != nil {
		t.Fatalf("guideBody is not valid JSON: %v", err)
	}
	if got := root["error_code"]; got != float64(0) {
		t.Fatalf("error_code = %v, want 0", got)
	}

	cfg, ok := root["config"].(map[string]any)
	if !ok {
		t.Fatal("config is missing or not an object")
	}
	for _, key := range []string{"content", "sub_content"} {
		if _, ok := cfg[key].(string); !ok {
			t.Fatalf("config.%s is missing or not a string", key)
		}
	}
	if !strings.Contains(cfg["sub_content"].(string), "x") {
		t.Fatalf("config.sub_content must contain the x placeholder: %v", cfg["sub_content"])
	}
	for _, key := range []string{"content_list", "content_list_action", "button_list", "pay_after_use"} {
		if _, ok := cfg[key].([]any); !ok {
			t.Fatalf("config.%s is missing or not an array", key)
		}
	}
	if _, ok := cfg["show_content_list"].(bool); !ok {
		t.Fatal("config.show_content_list is missing or not a bool")
	}
	if _, ok := cfg["show_scan_qr_button"].(bool); !ok {
		t.Fatal("config.show_scan_qr_button is missing or not a bool")
	}
	if got := cfg["need_show_pay_after_use"]; got != float64(0) {
		t.Fatalf("config.need_show_pay_after_use = %v, want 0", got)
	}

	pi, ok := cfg["priviledge_info"].(map[string]any)
	if !ok {
		t.Fatal("config.priviledge_info is missing or not an object")
	}
	if got := pi["priviledge_num"]; got != float64(10) {
		t.Fatalf("priviledge_num = %v, want 10", got)
	}
	pl, ok := pi["priviledge_list"].(map[string]any)
	if !ok {
		t.Fatal("config.priviledge_info.priviledge_list is missing or not an object")
	}
	consume, ok := pl["consume_priviledge_list"].([]any)
	if !ok || len(consume) != 0 {
		t.Fatalf("consume_priviledge_list = %v, want empty array", pl["consume_priviledge_list"])
	}
	notConsume, ok := pl["not_consume_priviledge_list"].([]any)
	if !ok || len(notConsume) != 1 {
		t.Fatalf("not_consume_priviledge_list = %v, want one ticket", pl["not_consume_priviledge_list"])
	}
	ticket, ok := notConsume[0].(map[string]any)
	if !ok {
		t.Fatal("ticket is not an object")
	}
	for _, key := range []string{"id", "object_id", "object_name"} {
		if v, ok := ticket[key].(string); !ok || v == "" {
			t.Fatalf("ticket.%s is missing or not a non-empty string", key)
		}
	}
	if got := ticket["object_type"]; got != float64(1) {
		t.Fatalf("ticket.object_type = %v, want 1", got)
	}
	if got, ok := ticket["object_endtime"].(float64); !ok || got <= 0 {
		t.Fatalf("ticket.object_endtime = %v, want a positive number", ticket["object_endtime"])
	}

	tray, ok := cfg["tray_sub_tip"].(map[string]any)
	if !ok {
		t.Fatal("config.tray_sub_tip is missing or not an object")
	}
	for _, key := range []string{"free_sub_tip", "priviledge_sub_tip"} {
		tip, ok := tray[key].(map[string]any)
		if !ok {
			t.Fatalf("tray_sub_tip.%s is missing or not an object", key)
		}
		for _, field := range []string{"content", "content_ext"} {
			if v, ok := tip[field].(string); !ok || v == "" {
				t.Fatalf("tray_sub_tip.%s.%s is missing or not a non-empty string", key, field)
			}
		}
	}
	if !strings.Contains(tray["priviledge_sub_tip"].(map[string]any)["content_ext"].(string), "<em>") {
		t.Fatal("content_ext should keep inline HTML tags")
	}
}
