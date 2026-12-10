package dto

import "github.com/QuantumNous/new-api/relaykit/types"

type ModelArchitecture struct {
	InputModalities []string `json:"input_modalities"`
}

// 这里不好动就不动了，本来想独立出来的（
type OpenAIModels struct {
	Architecture           *ModelArchitecture   `json:"architecture,omitempty"`
	ContextLength          *int64               `json:"context_length,omitempty"`
	MaxOutputTokens        *int64               `json:"max_output_tokens,omitempty"`
	Id                     string               `json:"id"`
	Object                 string               `json:"object"`
	Created                int                  `json:"created"`
	OwnedBy                string               `json:"owned_by"`
	SupportedEndpointTypes []types.EndpointType `json:"supported_endpoint_types"`
}

type AnthropicModel struct {
	Architecture    *ModelArchitecture `json:"architecture,omitempty"`
	ContextLength   *int64             `json:"context_length,omitempty"`
	MaxOutputTokens *int64             `json:"max_output_tokens,omitempty"`
	ID              string             `json:"id"`
	CreatedAt       string             `json:"created_at"`
	DisplayName     string             `json:"display_name"`
	Type            string             `json:"type"`
}

type GeminiModel struct {
	Architecture               *ModelArchitecture `json:"architecture,omitempty"`
	ContextLength              *int64             `json:"context_length,omitempty"`
	MaxOutputTokens            *int64             `json:"max_output_tokens,omitempty"`
	Name                       any                `json:"name"`
	BaseModelId                any                `json:"baseModelId"`
	Version                    any                `json:"version"`
	DisplayName                any                `json:"displayName"`
	Description                any                `json:"description"`
	InputTokenLimit            any                `json:"inputTokenLimit"`
	OutputTokenLimit           any                `json:"outputTokenLimit"`
	SupportedGenerationMethods []any              `json:"supportedGenerationMethods"`
	Thinking                   any                `json:"thinking"`
	Temperature                any                `json:"temperature"`
	MaxTemperature             any                `json:"maxTemperature"`
	TopP                       any                `json:"topP"`
	TopK                       any                `json:"topK"`
}
