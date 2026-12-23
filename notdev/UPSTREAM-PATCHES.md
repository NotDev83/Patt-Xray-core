# NotDev core integration patches

The NotDev adapter uses the Patt-Xray-core implementation in this repository
directly.

## Outbound transport security

- VLESS without TLS/REALITY is allowed, including for public destination
  addresses.
- Trojan without TLS is also allowed, including for public destination
  addresses.
- Explicit TLS/REALITY transport settings remain supported.
- XDrive's separate VLESS encryption, flow, and multiplex restrictions remain
  enforced by `validateXDrive`; this compatibility change does not bypass them.

Regression tests:
- `TestValidateOutboundTransportSecurityAllowsVLESSWithoutTLS`
- `TestValidateOutboundTransportSecurityAllowsTrojanWithoutTLS`
- `TestValidateOutboundTransportSecurityAllowsTLSForBothProtocols`

Patt-Xray-core's FinalMask, XDNS, XICMP, XMC, UDP Hop, TURN, and other supported
transport features remain in the core. The NotDev adapter registers the
available protocol and transport modules so JSON configurations can reach those
features without vendoring a second copy of Xray-core.
