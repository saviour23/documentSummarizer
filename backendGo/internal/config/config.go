// Package config loads runtime settings for the Document Summarizer API.
//
// Settings mirror the Python backend's app/config.py: every field has a
// sensible default, and can be overridden by an environment variable of the
// same name (upper-cased) or by an entry in a ".env" file in the working
// directory. Environment variables always take precedence over ".env"
// values, matching pydantic-settings' behaviour.
package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Settings holds all configuration needed to run the API server.
type Settings struct {
	// BedrockModelID is the AWS Bedrock model invoked for summarization/chat.
	BedrockModelID string
	// BedrockRegion is the AWS region hosting the Bedrock endpoint.
	BedrockRegion string
	// GuardrailID identifies the Bedrock Guardrail applied to every call.
	GuardrailID string
	// GuardrailVersion is the version of the above guardrail.
	GuardrailVersion string
	// AllowedOrigins lists the origins permitted by CORS.
	AllowedOrigins []string
	// Host is the interface the HTTP server binds to.
	Host string
	// Port is the TCP port the HTTP server listens on.
	Port string
}

// Load reads Settings from a ".env" file (if present) and the process
// environment. It never fails: missing or malformed ".env" files are
// logged and ignored, falling back to defaults/environment variables only,
// so the server can still start in environments (e.g. containers) that
// inject configuration purely via the environment.
func Load() Settings {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("config: could not read .env file: %v", err)
	}

	return Settings{
		BedrockModelID:   getEnv("BEDROCK_MODEL_ID", "amazon.nova-micro-v1:0"),
		BedrockRegion:    getEnv("BEDROCK_REGION", "ap-southeast-2"),
		GuardrailID:      getEnv("GUARDRAIL_ID", "1r4z684j8o4f"),
		GuardrailVersion: getEnv("GUARDRAIL_VERSION", "1"),
		AllowedOrigins:   getEnvList("ALLOWED_ORIGINS", []string{"http://localhost:4200"}),
		Host:             getEnv("HOST", "0.0.0.0"),
		Port:             getEnv("PORT", "8000"),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// getEnvList reads a comma-separated environment variable into a string
// slice, e.g. ALLOWED_ORIGINS="http://a.com,http://b.com".
func getEnvList(key string, fallback []string) []string {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}
