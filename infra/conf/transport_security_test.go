package conf

import (
	"testing"

	"github.com/xtls/xray-core/app/proxyman"
	"github.com/xtls/xray-core/transport/internet"
)

func TestValidateOutboundTransportSecurityAllowsVLESSWithoutTLS(t *testing.T) {
	if err := validateOutboundTransportSecurity(&VLessOutboundConfig{}, &proxyman.SenderConfig{}); err != nil {
		t.Fatalf("VLESS without TLS should be allowed: %v", err)
	}
}

func TestValidateOutboundTransportSecurityAllowsTrojanWithoutTLS(t *testing.T) {
	if err := validateOutboundTransportSecurity(&TrojanClientConfig{}, &proxyman.SenderConfig{}); err != nil {
		t.Fatalf("Trojan without TLS should be allowed: %v", err)
	}
}

func TestValidateOutboundTransportSecurityAllowsTLSForBothProtocols(t *testing.T) {
	for name, config := range map[string]interface{}{
		"VLESS":  &VLessOutboundConfig{},
		"Trojan": &TrojanClientConfig{},
	} {
		t.Run(name, func(t *testing.T) {
			settings := &proxyman.SenderConfig{
				StreamSettings: &internet.StreamConfig{SecurityType: "tls"},
			}
			if err := validateOutboundTransportSecurity(config, settings); err != nil {
				t.Fatalf("%s with TLS should be allowed: %v", name, err)
			}
		})
	}
}
