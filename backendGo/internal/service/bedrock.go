// Package service contains the business logic of the API: validation, text
// extraction, and the AWS Bedrock integration used to generate summaries
// and chat answers.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"

	"documentsummarizer/backendgo/internal/config"
	"documentsummarizer/backendgo/internal/schema"
)

// stylePrompts maps a summary style to the instruction sent to the model,
// identical wording to the Python backend's _STYLE_PROMPTS.
var stylePrompts = map[string]string{
	"brief":    "Summarize the following text in 3-5 concise sentences.",
	"bullets":  "Summarize the following text as a bullet point list of key points.",
	"detailed": "Write a detailed summary of the following text in 2-3 paragraphs.",
}

// SSEEvent is one unit of a streamed response. Exactly one of Text or Err
// is set for a data event; Done marks the end of the stream. The HTTP
// layer is responsible for turning this into wire-format SSE, keeping this
// package free of transport concerns.
type SSEEvent struct {
	Text string
	Err  string
	Done bool
}

// message / content mirror the Bedrock Converse-style request body used by
// Amazon Nova models: {"messages": [{"role": ..., "content": [{"text": ...}]}]}.
type contentBlock struct {
	Text string `json:"text"`
}

type message struct {
	Role    string         `json:"role"`
	Content []contentBlock `json:"content"`
}

type invokeRequest struct {
	Messages []message `json:"messages"`
}

// invokeResponse is the shape of a non-streaming Nova invoke_model reply:
// {"output": {"message": {"content": [{"text": "..."}]}}}.
type invokeResponse struct {
	Output struct {
		Message struct {
			Content []contentBlock `json:"content"`
		} `json:"message"`
	} `json:"output"`
}

// streamChunk is the shape of one decoded event from
// invoke_model_with_response_stream's body: only contentBlockDelta events
// carry text, matching what the Python backend reads.
type streamChunk struct {
	ContentBlockDelta struct {
		Delta struct {
			Text string `json:"text"`
		} `json:"delta"`
	} `json:"contentBlockDelta"`
}

// BedrockClient wraps the AWS Bedrock Runtime client with the model,
// region, and guardrail configuration needed for every call.
type BedrockClient struct {
	client           *bedrockruntime.Client
	modelID          string
	guardrailID      string
	guardrailVersion string
}

// NewBedrockClient loads AWS credentials/region from the environment (the
// standard SDK credential chain: env vars, shared config, IAM role, etc.)
// and returns a client ready to invoke the configured model.
func NewBedrockClient(ctx context.Context, cfg config.Settings) (*BedrockClient, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.BedrockRegion))
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}
	return &BedrockClient{
		client:           bedrockruntime.NewFromConfig(awsCfg),
		modelID:          cfg.BedrockModelID,
		guardrailID:      cfg.GuardrailID,
		guardrailVersion: cfg.GuardrailVersion,
	}, nil
}

func promptFor(style string) string {
	if p, ok := stylePrompts[style]; ok {
		return p
	}
	return stylePrompts["brief"]
}

func buildSummaryBody(text, style string) ([]byte, error) {
	req := invokeRequest{
		Messages: []message{
			{
				Role:    "user",
				Content: []contentBlock{{Text: fmt.Sprintf("%s\n\n---\n\n%s", promptFor(style), text)}},
			},
		},
	}
	return json.Marshal(req)
}

func buildChatBody(document, question string, history []schema.ChatMessage) ([]byte, error) {
	messages := []message{
		{
			Role: "user",
			Content: []contentBlock{{Text: fmt.Sprintf(
				"I have a document for you to analyze:\n\n---\n%s\n---\n\nPlease answer questions about this document only. If the answer is not found in the document, say so.",
				document,
			)}},
		},
		{
			Role:    "assistant",
			Content: []contentBlock{{Text: "I've read the document and I'm ready to answer your questions."}},
		},
	}
	for _, turn := range history {
		messages = append(messages, message{Role: turn.Role, Content: []contentBlock{{Text: turn.Content}}})
	}
	messages = append(messages, message{Role: "user", Content: []contentBlock{{Text: question}}})

	return json.Marshal(invokeRequest{Messages: messages})
}

// GetSummary performs a single blocking Bedrock invocation and returns the
// generated summary text.
func (c *BedrockClient) GetSummary(ctx context.Context, text, style string) (string, error) {
	log.Printf("bedrock: invoking style=%s text_length=%d", style, len(text))

	body, err := buildSummaryBody(text, style)
	if err != nil {
		return "", fmt.Errorf("build request body: %w", err)
	}

	out, err := c.client.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:             aws.String(c.modelID),
		GuardrailIdentifier: aws.String(c.guardrailID),
		GuardrailVersion:    aws.String(c.guardrailVersion),
		ContentType:         aws.String("application/json"),
		Body:                body,
	})
	if err != nil {
		log.Printf("bedrock: invoke_model failed: %v", err)
		return "", fmt.Errorf("bedrock invoke_model: %w", err)
	}

	var resp invokeResponse
	if err := json.Unmarshal(out.Body, &resp); err != nil {
		return "", fmt.Errorf("decode bedrock response: %w", err)
	}
	if len(resp.Output.Message.Content) == 0 {
		return "", fmt.Errorf("bedrock response contained no content")
	}
	return resp.Output.Message.Content[0].Text, nil
}

// StreamSummary invokes Bedrock in streaming mode and returns a channel of
// SSEEvents: zero or more Text events followed by a final Done event, or a
// single Err event on failure. The channel is always closed by the
// producing goroutine.
func (c *BedrockClient) StreamSummary(ctx context.Context, text, style string) <-chan SSEEvent {
	log.Printf("bedrock: streaming style=%s text_length=%d", style, len(text))
	body, err := buildSummaryBody(text, style)
	if err != nil {
		return errChannel(fmt.Sprintf("failed to build request: %v", err))
	}
	return c.stream(ctx, body, "Failed to generate summary. Please try again.")
}

// StreamChat invokes Bedrock in streaming mode with the document as context
// plus prior conversation history, returning answers to freeform questions
// about the document.
func (c *BedrockClient) StreamChat(ctx context.Context, document, question string, history []schema.ChatMessage) <-chan SSEEvent {
	log.Printf("bedrock: streaming chat question_length=%d history_turns=%d", len(question), len(history))
	body, err := buildChatBody(document, question, history)
	if err != nil {
		return errChannel(fmt.Sprintf("failed to build request: %v", err))
	}
	return c.stream(ctx, body, "Failed to generate response. Please try again.")
}

// stream is the shared implementation behind StreamSummary and StreamChat:
// it opens a Bedrock response stream and forwards each contentBlockDelta as
// a Text event.
func (c *BedrockClient) stream(ctx context.Context, body []byte, clientErrMsg string) <-chan SSEEvent {
	events := make(chan SSEEvent)

	go func() {
		defer close(events)

		out, err := c.client.InvokeModelWithResponseStream(ctx, &bedrockruntime.InvokeModelWithResponseStreamInput{
			ModelId:             aws.String(c.modelID),
			GuardrailIdentifier: aws.String(c.guardrailID),
			GuardrailVersion:    aws.String(c.guardrailVersion),
			ContentType:         aws.String("application/json"),
			Body:                body,
		})
		if err != nil {
			log.Printf("bedrock: invoke_model_with_response_stream failed: %v", err)
			events <- SSEEvent{Err: clientErrMsg}
			return
		}

		stream := out.GetStream()
		defer stream.Close()

		for event := range stream.Events() {
			chunk, ok := event.(*types.ResponseStreamMemberChunk)
			if !ok {
				continue
			}
			var decoded streamChunk
			if err := json.Unmarshal(chunk.Value.Bytes, &decoded); err != nil {
				log.Printf("bedrock: could not decode stream chunk: %v", err)
				continue
			}
			if text := decoded.ContentBlockDelta.Delta.Text; text != "" {
				events <- SSEEvent{Text: text}
			}
		}

		if err := stream.Err(); err != nil {
			log.Printf("bedrock: response stream error: %v", err)
			events <- SSEEvent{Err: clientErrMsg}
			return
		}

		events <- SSEEvent{Done: true}
	}()

	return events
}

func errChannel(msg string) <-chan SSEEvent {
	ch := make(chan SSEEvent, 1)
	ch <- SSEEvent{Err: msg}
	close(ch)
	return ch
}
