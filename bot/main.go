package main

import (
	"encoding/json"
	"log"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
)

type LineRequest struct {
	Events      []Event `json:"events"`
	Destination string  `json:"destination"`
}

type Event struct {
	Type       string  `json:"type"`
	ReplyToken string  `json:"replyToken"`
	Source     Source  `json:"source"`
	Timestamp  int64   `json:"timestamp"`
	Message    Message `json:"message"`
}

type Message struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Text string `json:"text"`
}

type Source struct {
	UserID  string `json:"userId"`
	GroupID string `json:"groupId"`
	Type    string `json:"type"`
}

func (data Source) GetId() string {
	switch data.Type {
	case "user":
		return data.UserID
	case "group":
		return data.GroupID
	}
	return "error"
}

func ok() (events.APIGatewayV2HTTPResponse, error) {
	return events.APIGatewayV2HTTPResponse{Body: "aaa", StatusCode: 200}, nil
}

func Handler(request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var myLineRequest LineRequest
	if err := json.Unmarshal([]byte(request.Body), &myLineRequest); err != nil {
		log.Printf("json parse error: %v", err)
		return ok()
	}
	if len(myLineRequest.Events) == 0 {
		return ok()
	}

	event := myLineRequest.Events[0]
	message := strings.Split(event.Message.Text, " ")
	if len(message) < 2 || message[0] != "bot" {
		return ok()
	}

	var result string
	switch message[1] {
	case "rand":
		if len(message) < 3 {
			result = "Please enter rand or id"
		} else {
			result = RandomChoice(message[2:])
		}
	case "id":
		result = event.Source.GetId()
	default:
		result = "Please enter rand or id"
	}

	bot, err := messaging_api.NewMessagingApiAPI(os.Getenv("LINE_ACCESS_TOKEN"))
	if err != nil {
		log.Printf("line client error: %v", err)
		return ok()
	}
	if _, err := bot.ReplyMessage(&messaging_api.ReplyMessageRequest{
		ReplyToken: event.ReplyToken,
		Messages: []messaging_api.MessageInterface{
			messaging_api.TextMessage{Text: result},
		},
	}); err != nil {
		log.Printf("reply error: %v", err)
	}
	return ok()
}

func main() {
	lambda.Start(Handler)
}
