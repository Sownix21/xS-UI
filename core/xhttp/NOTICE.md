# XHTTP sources

The transport settings, request metadata, padding, connection pool and HTTP transport
setup adapt [sing-box-extended](https://github.com/shtorm-7/sing-box-extended/tree/e9c1af7515507aaed92385553fc7add38fbe5d2f/transport/v2rayxhttp)
and its option/v2ray_transport.go. The outbound adapters under core/protocol
adapt [sing-box 1.14.12](https://github.com/SagerNet/sing-box/tree/v1.14.12/protocol).
Copyright (C) 2022 by nekohasekai <contact-sagernet@sekai.icu> and contributors.
Distributed under GPL-3.0-or-later. See [LICENSE](../../LICENSE).
Changes for xS-UI include strict option validation, trusted proxy boundaries,
bounded session management, cancellation and integration with the existing router.
