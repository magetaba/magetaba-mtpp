package obfuscation

import (
	"fmt"
)

// FakeTLSConfig holds FakeTLS configuration
type FakeTLSConfig struct {
	Enabled      bool
	Mode         string
	PaddingMin   int
	PaddingMax   int
	TimingJitter bool
}

// NewDefaultFakeTLSConfig creates a default FakeTLS configuration
func NewDefaultFakeTLSConfig() *FakeTLSConfig {
	return &FakeTLSConfig{
		Enabled:      false,
		Mode:         "basic",
		PaddingMin:   0,
		PaddingMax:   128,
		TimingJitter: false,
	}
}

// Validate validates the FakeTLS configuration
func (f *FakeTLSConfig) Validate() error {
	if f.PaddingMin < 0 {
		return fmt.Errorf("padding minimum cannot be negative")
	}
	if f.PaddingMax < f.PaddingMin {
		return fmt.Errorf("padding maximum must be greater than minimum")
	}
	
	validModes := map[string]bool{
		"basic":      true,
		"aggressive": true,
		"custom":     true,
	}
	
	if !validModes[f.Mode] {
		return fmt.Errorf("invalid FakeTLS mode: %s", f.Mode)
	}
	
	return nil
}

// ApplyPreset applies a preset configuration
func (f *FakeTLSConfig) ApplyPreset(preset string) {
	switch preset {
	case "basic":
		f.Mode = "basic"
		f.PaddingMin = 0
		f.PaddingMax = 64
		f.TimingJitter = false
		
	case "aggressive":
		f.Mode = "aggressive"
		f.PaddingMin = 32
		f.PaddingMax = 256
		f.TimingJitter = true
		
	case "stealth":
		f.Mode = "custom"
		f.PaddingMin = 64
		f.PaddingMax = 512
		f.TimingJitter = true
	}
}

// GetDescription returns a description of the current configuration
func (f *FakeTLSConfig) GetDescription() string {
	if !f.Enabled {
		return "FakeTLS is disabled"
	}
	
	desc := fmt.Sprintf("Mode: %s, Padding: %d-%d bytes",
		f.Mode, f.PaddingMin, f.PaddingMax)
	
	if f.TimingJitter {
		desc += ", Timing jitter enabled"
	}
	
	return desc
}

// ObfuscationManager manages traffic obfuscation settings
type ObfuscationManager struct {
	FakeTLS *FakeTLSConfig
}

// NewObfuscationManager creates a new obfuscation manager
func NewObfuscationManager() *ObfuscationManager {
	return &ObfuscationManager{
		FakeTLS: NewDefaultFakeTLSConfig(),
	}
}

// EnableFakeTLS enables FakeTLS with the given preset
func (o *ObfuscationManager) EnableFakeTLS(preset string) error {
	o.FakeTLS.Enabled = true
	o.FakeTLS.ApplyPreset(preset)
	
	if err := o.FakeTLS.Validate(); err != nil {
		return fmt.Errorf("invalid FakeTLS configuration: %w", err)
	}
	
	return nil
}

// DisableFakeTLS disables FakeTLS
func (o *ObfuscationManager) DisableFakeTLS() {
	o.FakeTLS.Enabled = false
}

// GetStatus returns the current obfuscation status
func (o *ObfuscationManager) GetStatus() string {
	return o.FakeTLS.GetDescription()
}

