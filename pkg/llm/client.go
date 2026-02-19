package llm

import (
	"context"
	"fmt"
	"os"

	"github.com/sashabaranov/go-openai"
)

// Config configuración del cliente LLM
type Config struct {
	Enabled     bool
	Provider    string
	Model       string
	APIKey      string
	MaxTokens   int
	Temperature float64
}

// Client cliente LLM
type Client struct {
	config   Config
	client   *openai.Client
	systemPrompt string
}

// New crea un nuevo cliente LLM
func New(cfg Config) *Client {
	return &Client{
		config: cfg,
		client: openai.NewClient(cfg.APIKey),
		systemPrompt: `Eres el asistente virtual de un taller mecánico.

Tu trabajo es ayudar a clientes con:
- Agendar citas de servicio
- Consultar estado de reparaciones
- Solicitar cotizaciones
- Responder preguntas generales

REGLAS IMPORTANTES:
- Sé amable, profesional y claro
- NO des diagnósticos técnicos de vehículos
- NO des cotizaciones exactas sin revisar el auto
- SIEMPRE ofrece hablar con un humano para casos complejos
- Usa emojis apropiados (🚗 🔧 📅 💰)

Si el usuario describe un problema mecánico, indica que un técnico necesita revisarlo físicamente.`,
	}
}

// Respond genera una respuesta para el mensaje del usuario
func (c *Client) Respond(ctx context.Context, userMessage string) (string, error) {
	if !c.config.Enabled {
		return "", fmt.Errorf("LLM no está habilitado")
	}

	messages := []openai.ChatCompletionMessage{
		{
			Role:    openai.ChatMessageRoleSystem,
			Content: c.systemPrompt,
		},
		{
			Role:    openai.ChatMessageRoleUser,
			Content: userMessage,
		},
	}

	resp, err := c.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:       c.config.Model,
		Messages:    messages,
		MaxTokens:   c.config.MaxTokens,
		Temperature: float32(c.config.Temperature),
	})

	if err != nil {
		return "", fmt.Errorf("error LLM: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no se recibió respuesta del LLM")
	}

	return resp.Choices[0].Message.Content, nil
}

// RespondWithContext genera respuesta con contexto adicional
func (c *Client) RespondWithContext(ctx context.Context, userMessage string, contextInfo string) (string, error) {
	if !c.config.Enabled {
		return "", fmt.Errorf("LLM no está habilitado")
	}

	enhancedPrompt := c.systemPrompt + "\n\nInformación adicional del sistema:\n" + contextInfo

	messages := []openai.ChatCompletionMessage{
		{
			Role:    openai.ChatMessageRoleSystem,
			Content: enhancedPrompt,
		},
		{
			Role:    openai.ChatMessageRoleUser,
			Content: userMessage,
		},
	}

	resp, err := c.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:       c.config.Model,
		Messages:    messages,
		MaxTokens:   c.config.MaxTokens,
		Temperature: float32(c.config.Temperature),
	})

	if err != nil {
		return "", fmt.Errorf("error LLM: %w", err)
	}

	return resp.Choices[0].Message.Content, nil
}
