# Secret

Read what a Secret holds without handing its data around: when the certificate in a TLS Secret expires.

## Reference

| Function | Description |
|----------|-------------|
| [`tlsSecretNotAfter`](#tlssecretnotafter) | Returns when the certificate in a TLS Secret's tls.crt expires, as RFC 3339 in UTC: the first certificate, the server's own when tls.crt holds a chain. |

## Functions

### tlsSecretNotAfter

`tlsSecretNotAfter` returns when the certificate in a TLS Secret's tls.crt expires, as RFC 3339 in UTC: the first certificate, the server's own when tls.crt holds a chain. "" when the Secret has no tls.crt; an error when it isn't a PEM certificate. Works for any Secret that holds one, cert-manager's or not.

```text
{{ tlsSecretNotAfter .tlsSecret }}  → "2030-01-01T00:00:00Z"
```
