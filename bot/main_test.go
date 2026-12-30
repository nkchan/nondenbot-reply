package main

import (
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestHandlerNoEvents(t *testing.T) {
	resp, err := Handler(events.APIGatewayV2HTTPRequest{Body: `{"events":[],"destination":"x"}`})
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
}

func TestHandlerNonBotMessage(t *testing.T) {
	body := `{"events":[{"type":"message","replyToken":"t","source":{"type":"user","userId":"U1"},"message":{"type":"text","id":"1","text":"hello"}}]}`
	resp, err := Handler(events.APIGatewayV2HTTPRequest{Body: body})
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
}

func TestRandomChoice(t *testing.T) {
	got := RandomChoice([]string{"a"})
	if got != "a" {
		t.Fatalf("got %q", got)
	}
}

func TestSourceGetId(t *testing.T) {
	if got := (Source{Type: "group", GroupID: "G1"}).GetId(); got != "G1" {
		t.Fatalf("got %q", got)
	}
}
