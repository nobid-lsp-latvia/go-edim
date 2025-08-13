// SPDX-License-Identifier: EUPL-1.2

package verifier

import (
	"errors"
	"time"

	"azugo.io/core/validation"
	"github.com/spf13/viper"
)

// Configuration is the configuration with private key for the auth system middleware.
type Configuration struct {
	URL                  string        `mapstructure:"url" validate:"required"`
	PresentRetries       int           `mapstructure:"present_retries"`
	PresentWaitInSeconds int           `mapstructure:"present_wait_in_seconds"`
	PresentTTL           time.Duration `mapstructure:"present_ttl" validate:"required,gt=0"`
}

// Bind configuration section.
func (c *Configuration) Bind(prefix string, v *viper.Viper) {
	v.SetDefault(prefix+".present_retries", 24)
	v.SetDefault(prefix+".present_wait_in_seconds", 5)
	v.SetDefault(prefix+".present_ttl", 10*time.Minute)

	_ = v.BindEnv(prefix+".url", "VERIFIER_BACKEND_URL")
	_ = v.BindEnv(prefix+".present_retries", "VERIFIER_BACKEND_PRESENT_RETRIES")
	_ = v.BindEnv(prefix+".present_wait_in_seconds", "VERIFIER_BACKEND_VERIFY_WAIT_IN_SECONDS")
	_ = v.BindEnv(prefix+".present_ttl", "VERIFIER_CACHE_TTL")
}

// Validate application configuration.
func (c *Configuration) Validate(validate *validation.Validate) error {
	if c.URL == "" {
		return errors.New("environment variable VERIFIER_BACKEND_URL is required")
	}

	return validate.Struct(c)
}
