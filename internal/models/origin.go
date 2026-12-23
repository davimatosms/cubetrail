package models

// Origin says who pays for the tokens of a provider.
type Origin string

const (
	OriginLocal Origin = "local" // The computer of the user.
	OriginPlan  Origin = "plan"  // A plan the user already has.
	OriginKey   Origin = "key"   // An API key, charged by use.
)

// OriginOf classifies a provider.
func OriginOf(provider string) Origin {
	switch provider {
	case ProviderOllama:
		return OriginLocal
	case ProviderClaudeCode, ProviderChatGPT:
		return OriginPlan
	default:
		return OriginKey
	}
}
