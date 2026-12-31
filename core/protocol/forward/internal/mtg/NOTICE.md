# MTProxy transport support

The essentials, obfuscation and TLS record helpers here are a subset of
[mtg-multi](https://github.com/shtorm-7/mtg-multi/tree/9d99ed3328f6ccab4078106ecfd564b65cb2273a),
a fork of dolonet/mtg-multi. See LICENSE for the MIT notice.
Imports are local so the panel can use the protocol implementation without
the standalone proxy's dialer, fronting, administrative API or worker pool.
The panel owns authentication lifetime, routing, accounting and shutdown.
