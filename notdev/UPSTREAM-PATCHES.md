# NotDev core integration patches

The NotDev adapter uses the Patt-Xray-core implementation in this repository
directly. The following compatibility patch is maintained in the core:

## Outbound transport security

- VLESS without TLS/REALITY is allowed, including for public destination
  addresses. This preserves the behavior required by NotDev's VLESS profiles.
- Trojan without TLS remains rejected for public destinations. Private,
  loopback, link-local, and configured private-domain destinations retain the
  existing exception.
- The shared outbound transport-security validation is enabled in the config
  builder; it is not bypassed globally.

Regression tests:
- `TestValidateOutboundTransportSecurityAllowsVLESSWithoutTLS`
- `TestValidateOutboundTransportSecurityStillRejectsTrojanWithoutTLS`

Patt-Xray-core's FinalMask, XDNS, XICMP, XMC, UDP Hop, TURN, and other supported
transport features remain in the core. The NotDev adapter registers the
available protocol and transport modules so JSON configurations can reach those
features without vendoring a second copy of Xray-core.
