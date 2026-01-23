# porkbun-go

A Go client library for the [Porkbun DNS API](https://porkbun.com/api/json/v3/documentation).

## Installation

```bash
go get github.com/major/porkbun-go
```

Requires Go 1.21 or later.

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/major/porkbun-go"
)

func main() {
    ctx := context.Background()

    // Create client with credentials
    client := porkbun.NewClient("pk1_xxx", "sk1_xxx")

    // Or load from environment variables
    // export PORKBUN_API_KEY=pk1_xxx
    // export PORKBUN_SECRET_KEY=sk1_xxx
    client, err := porkbun.NewClientFromEnv()
    if err != nil {
        log.Fatal(err)
    }

    // Test connectivity
    resp, err := client.Ping(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Your IP: %s\n", resp.YourIP)
}
```

## Configuration

### Client Options

Customize the client with functional options:

```go
client := porkbun.NewClient(apiKey, secretKey,
    porkbun.WithTimeout(60*time.Second),
    porkbun.WithRetry(5, 2*time.Second, 2.0),
    porkbun.WithHTTPClient(customHTTPClient),
    porkbun.WithBaseURL("https://api-ipv4.porkbun.com/api/json/v3"),
)
```

| Option | Description | Default |
|--------|-------------|---------|
| `WithTimeout` | HTTP request timeout | 30s |
| `WithRetry` | Retry configuration (attempts, delay, backoff) | 3, 1s, 2.0 |
| `WithHTTPClient` | Custom `*http.Client` | Default client |
| `WithBaseURL` | API base URL | `https://api.porkbun.com/api/json/v3` |

### Environment Variables

| Variable | Description |
|----------|-------------|
| `PORKBUN_API_KEY` | Your Porkbun API key (starts with `pk1_`) |
| `PORKBUN_SECRET_KEY` | Your Porkbun secret key (starts with `sk1_`) |

Get your API credentials at https://porkbun.com/account/api

## DNS Records

### Listing Records

```go
// List all records for a domain
records, err := client.DNS.List(ctx, "example.com")
for _, r := range records {
    fmt.Printf("%s %s %s\n", r.Type, r.Name, r.Content)
}

// Get a specific record by ID
record, err := client.DNS.Get(ctx, "example.com", "123456789")

// Get records by type and subdomain
records, err := client.DNS.GetByNameType(ctx, "example.com", porkbun.RecordTypeA, "www")
```

### Creating Records

Use the type-safe record constructors with validation:

```go
// A record (IPv4)
record, err := porkbun.NewARecord("192.0.2.1",
    porkbun.WithName("www"),      // subdomain
    porkbun.WithTTL(3600),        // TTL in seconds (min 600)
    porkbun.WithNotes("Web server"),
)
if err != nil {
    log.Fatal(err) // Validation error
}
id, err := client.DNS.Create(ctx, "example.com", record)

// AAAA record (IPv6)
record, _ := porkbun.NewAAAARecord("2001:db8::1", porkbun.WithName("www"))
client.DNS.Create(ctx, "example.com", record)

// MX record (requires priority)
record, _ := porkbun.NewMXRecord("mail.example.com", 10)
client.DNS.Create(ctx, "example.com", record)

// TXT record
record, _ := porkbun.NewTXTRecord("v=spf1 include:_spf.google.com ~all")
client.DNS.Create(ctx, "example.com", record)

// CNAME record
record, _ := porkbun.NewCNAMERecord("example.github.io", porkbun.WithName("www"))
client.DNS.Create(ctx, "example.com", record)

// ALIAS record (for apex domain)
record, _ := porkbun.NewALIASRecord("example.github.io")
client.DNS.Create(ctx, "example.com", record)

// NS record
record, _ := porkbun.NewNSRecord("ns1.custom.com", porkbun.WithName("sub"))
client.DNS.Create(ctx, "example.com", record)

// SRV record (priority required)
record, _ := porkbun.NewSRVRecord("5 5060 sipserver.example.com", 10,
    porkbun.WithName("_sip._tcp"),
)
client.DNS.Create(ctx, "example.com", record)

// CAA record
record, _ := porkbun.NewCAARecord(`0 issue "letsencrypt.org"`)
client.DNS.Create(ctx, "example.com", record)

// TLSA record (for DANE)
record, _ := porkbun.NewTLSARecord("3 1 1 abc123...",
    porkbun.WithName("_443._tcp"),
)
client.DNS.Create(ctx, "example.com", record)

// HTTPS/SVCB records (priority required)
record, _ := porkbun.NewHTTPSRecord(`. alpn="h2,h3"`, 1)
client.DNS.Create(ctx, "example.com", record)

// SSHFP record
record, _ := porkbun.NewSSHFPRecord("1 1 abc123...")
client.DNS.Create(ctx, "example.com", record)
```

### Supported Record Types

| Type | Constructor | Priority Required |
|------|-------------|-------------------|
| A | `NewARecord` | No |
| AAAA | `NewAAAARecord` | No |
| MX | `NewMXRecord` | Yes |
| TXT | `NewTXTRecord` | No |
| CNAME | `NewCNAMERecord` | No |
| ALIAS | `NewALIASRecord` | No |
| NS | `NewNSRecord` | No |
| SRV | `NewSRVRecord` | Yes |
| TLSA | `NewTLSARecord` | No |
| CAA | `NewCAARecord` | No |
| HTTPS | `NewHTTPSRecord` | Yes |
| SVCB | `NewSVCBRecord` | Yes |
| SSHFP | `NewSSHFPRecord` | No |

### Editing Records

```go
// Edit by record ID
record, _ := porkbun.NewARecord("192.0.2.2", porkbun.WithName("www"))
err := client.DNS.Edit(ctx, "example.com", "123456789", record)

// Edit all records matching type and subdomain
err := client.DNS.EditByNameType(ctx, "example.com", porkbun.RecordTypeA, "www",
    porkbun.WithContent("192.0.2.3"),
    porkbun.WithEditTTL(7200),
)
```

### Deleting Records

```go
// Delete by ID
err := client.DNS.Delete(ctx, "example.com", "123456789")

// Delete all records matching type and subdomain
err := client.DNS.DeleteByNameType(ctx, "example.com", porkbun.RecordTypeA, "www")
```

## Domains

### Listing Domains

```go
// List all domains (paginated in chunks of 1000)
domains, err := client.Domains.List(ctx, 0, false)
for _, d := range domains {
    fmt.Printf("%s expires %s\n", d.Domain, d.ExpireDate)
}

// Include labels
domains, err := client.Domains.List(ctx, 0, true)
```

### Name Servers

```go
// Get current name servers
ns, err := client.Domains.GetNameServers(ctx, "example.com")
// ["maceio.ns.porkbun.com", "salvador.ns.porkbun.com", ...]

// Update name servers
err := client.Domains.UpdateNameServers(ctx, "example.com", []string{
    "ns1.custom.com",
    "ns2.custom.com",
})
```

### URL Forwarding

```go
// List forwarding rules
forwards, err := client.Domains.GetURLForwarding(ctx, "example.com")

// Add a redirect
err := client.Domains.AddURLForward(ctx, "example.com", &porkbun.URLForwardRequest{
    Subdomain:   "blog",
    Location:    "https://blog.example.com",
    Type:        "temporary",  // or "permanent"
    IncludePath: "yes",
    Wildcard:    "no",
})

// Delete a redirect
err := client.Domains.DeleteURLForward(ctx, "example.com", "12345")
```

### Glue Records

```go
// List glue records
records, err := client.Domains.GetGlueRecords(ctx, "example.com")

// Create glue record
err := client.Domains.CreateGlueRecord(ctx, "example.com", "ns1", []string{"192.0.2.1"})

// Update glue record
err := client.Domains.UpdateGlueRecord(ctx, "example.com", "ns1", []string{"192.0.2.2"})

// Delete glue record
err := client.Domains.DeleteGlueRecord(ctx, "example.com", "ns1")
```

## DNSSEC

```go
// Get DNSSEC records
records, err := client.DNSSEC.Get(ctx, "example.com")
for _, r := range records {
    fmt.Printf("KeyTag: %s, Algorithm: %s\n", r.KeyTag, r.Algorithm)
}

// Create DNSSEC record
err := client.DNSSEC.Create(ctx, "example.com", &porkbun.DNSSECRecordCreate{
    KeyTag:     "12345",
    Algorithm:  "13",
    DigestType: "2",
    Digest:     "abc123...",
})

// Delete DNSSEC record
err := client.DNSSEC.Delete(ctx, "example.com", "12345")
```

## SSL Certificates

Porkbun provides free SSL certificates for domains using their DNS.

```go
bundle, err := client.SSL.Retrieve(ctx, "example.com")
if err != nil {
    log.Fatal(err)
}

fmt.Println(bundle.CertificateChain)
fmt.Println(bundle.PrivateKey)
fmt.Println(bundle.PublicKey)
```

## Pricing

Get TLD pricing (no authentication required):

```go
pricing, err := porkbun.GetPricing(ctx)
if err != nil {
    log.Fatal(err)
}

comPricing := pricing["com"]
fmt.Printf(".com: Register $%s, Renew $%s\n",
    comPricing.Registration, comPricing.Renewal)
```

## Error Handling

All errors can be inspected using Go's `errors.Is` and `errors.As`:

```go
_, err := client.DNS.Get(ctx, "example.com", "invalid-id")

// Check error type with sentinel errors
if errors.Is(err, porkbun.ErrNotFound) {
    fmt.Println("Record not found")
}
if errors.Is(err, porkbun.ErrAuthentication) {
    fmt.Println("Invalid API credentials")
}
if errors.Is(err, porkbun.ErrRateLimit) {
    fmt.Println("Rate limited, try again later")
}
if errors.Is(err, porkbun.ErrValidation) {
    fmt.Println("Invalid input")
}

// Extract detailed error information
var apiErr *porkbun.Error
if errors.As(err, &apiErr) {
    fmt.Printf("API error: %s (HTTP %d)\n", apiErr.Message, apiErr.StatusCode)
}

// Check specific error types for additional context
var validationErr *porkbun.ValidationError
if errors.As(err, &validationErr) {
    fmt.Printf("Invalid field: %s\n", validationErr.Field)
}
```

### Error Types

| Type | Sentinel | Description |
|------|----------|-------------|
| `*Error` | - | Base error with message and HTTP status |
| `*AuthenticationError` | `ErrAuthentication` | Invalid or missing API credentials |
| `*NotFoundError` | `ErrNotFound` | Resource not found |
| `*RateLimitError` | `ErrRateLimit` | API rate limit exceeded |
| `*ValidationError` | `ErrValidation` | Invalid input data |

## Retry Behavior

The client automatically retries failed requests with exponential backoff:

- **Default**: 3 retries, 1s initial delay, 2x backoff multiplier
- **Retried**: Network errors, server errors (5xx), timeouts
- **Not retried**: Client errors (4xx), authentication errors, not found, rate limits, validation errors

Configure retry behavior:

```go
client := porkbun.NewClient(apiKey, secretKey,
    porkbun.WithRetry(5, 500*time.Millisecond, 1.5),
)
```

## API Documentation

- [Porkbun API Documentation](https://porkbun.com/api/json/v3/documentation)
- [Get API Credentials](https://porkbun.com/account/api)

## License

Apache 2.0
