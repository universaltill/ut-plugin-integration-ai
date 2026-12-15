package ai

import "slices"

// Capability is one AI feature an adapter can serve (ADR-0126 §6).
type Capability string

const (
	CapabilityIdentify     Capability = "identify"
	CapabilityAsk          Capability = "ask"
	CapabilityGenerate     Capability = "generate"
	CapabilityImage        Capability = "image" // served host-side today (till internal/bgremove)
	CapabilitySpeechToText Capability = "stt"
	CapabilityTextToSpeech Capability = "tts"
)

// allCapabilities lists every Capability; the drift test walks it.
var allCapabilities = []Capability{
	CapabilityIdentify, CapabilityAsk, CapabilityGenerate,
	CapabilityImage, CapabilitySpeechToText, CapabilityTextToSpeech,
}

// adapterSpec is an adapter's one declaration: what it serves and who runs it.
type adapterSpec struct {
	caps      []Capability
	hosted    bool // a vendor's API (claude, openai), not the shop's own server
	refImages bool // identify trait, not a capability: sends reference photos
}

func (a adapterSpec) has(c Capability) bool { return slices.Contains(a.caps, c) }

// Can reports whether the configured adapter declares c. A nil or disabled
// Service, or one without a provider, answers false.
func (s *Service) Can(c Capability) bool { return s.Enabled() && s.p != nil && s.p.spec().has(c) }
