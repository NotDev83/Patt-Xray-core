package conf

import (
	"testing"

	"github.com/xtls/xray-core/app/proxyman"
)

func TestValidateOutboundTransportSecurityAllowsVLESSWithoutTLS(t *testing.T) {
	err := validateOutboundTransportSecurity(&VLessOutboundConfig{}, &proxyman.SenderConfig{})
	if err != nil {
		t.Fatalf("VLESS without TLS should remain available for public destinations: %v", err)
	}
}

func TestValidateOutboundTransportSecurityStillRejectsTrojanWithoutTLS(t *testing.T) {
	err := validateOutboundTransportSecurity(&TrojanClientConfig{}, &proxyman.SenderConfig{})
	if err == nil {
		t.Fatal("Trojan without TLS must remain rejected for public destinations")
	}
}
