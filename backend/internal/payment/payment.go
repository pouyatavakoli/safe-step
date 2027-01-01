// Package payment selects the payment address for a donation and reports the
// payments mode. The "off" provider disables payments: no pay URL is ever
// produced and no donation is stored.
package payment

import "fmt"

// Provider turns a donation ID into a pay address and reports its mode.
// Mode is "" when payments are off and "test" for the sample test provider.
type Provider interface {
	PayURL(donationID uint) string
	Mode() string
}

type offProvider struct{}

func (offProvider) PayURL(uint) string { return "" }
func (offProvider) Mode() string       { return "" }

type testProvider struct{}

func (testProvider) PayURL(id uint) string { return fmt.Sprintf("/cats/pay/%d", id) }
func (testProvider) Mode() string          { return "test" }

// FromConfig builds the provider for the PAYMENTS value: empty disables
// payments, "test" enables the sample provider, anything else is an error.
func FromConfig(value string) (Provider, error) {
	switch value {
	case "":
		return offProvider{}, nil
	case "test":
		return testProvider{}, nil
	default:
		return nil, fmt.Errorf("PAYMENTS %q is not supported: set it to empty or \"test\"", value)
	}
}
