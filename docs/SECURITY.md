# Safety and security
Never delete sources or overwrite conflicting destinations. Reject overlapping roots, duplicate destination names (including filesystem case/normalization collisions), symlink traversal, unsafe paths and changed mount identity. Revalidate before writes; use no-clobber publication primitives and safe directory-relative operations where supported. Fail closed when guarantees cannot be met. Verify content, not just size/date; immediate checksum is not proof of persistence after remount. Report skipped metadata and files. Clean only known generated artifacts scoped to validated projects, reject filesystem roots/home and mount crossings, never follow symlinks; revalidate plan before apply and protect against races. No automatic sudo. Keep logs private and avoid embedding user paths in public fixtures. No public IP lookup without explicit intent. Tests use disposable directories only. Back up valuable data before disk diagnostics; this tool is not a repair utility.

System cleanup: validate actual tool target, ownership, mount and symlink boundaries; refuse root, unknown Docker endpoints and unsafe configuration paths. Dry-run cannot invoke mutating external commands or create persistent history. Never delete Docker volumes automatically; require typed confirmation and recheck associations. Protect active SDK/runtime/device/IDE versions; do not treat missing evidence as permission. Public IP lookup is opt-in HTTPS only; validate responses, set timeout, avoid logging IP by default. Review machine-specific legacy constants before publishing.

Mobile: inspect descendants before selecting a parent build directory; never remove a parent containing protected release/unknown outputs, signing material, source, or unclassified content. No global caches or dependencies by default. Detect active builds and refuse apply when active or safety cannot be established. Protect custom outputs, archives, symlinks, mount boundaries and nested unrelated projects. Separate release consent cannot be bypassed by --yes.

## Phase 1 boundary

Help and version do not read user configuration. Validation reads a bounded regular file and creates no state. Do not probe the network, run external programs, open logs or write history. Convert failures to stable codes and localized text. Log only fixed event names and approved fields. Never include raw parser errors, arguments, YAML, file names, environment values, IPs or command output.

Reject symbolic links in the configuration path, check the opened file identity and reject nonregular inputs. These checks reduce exposure to substitution. They cannot guarantee a consistent snapshot under concurrent writes, detect every mount change or eliminate ancestor races on every OS. Use trusted local directories. OS access timestamps and filesystem-level side effects of a read are outside the CLI's control.

## Future operation gates

- Validate the complete source and target map before copying. Reject overlap in both directions, including writes into a different source. Check containment and identity at use time. A pathname check followed by an ordinary rename leaves a time-of-check/time-of-use race. Require exclusive publication on the actual destination filesystem. Never fall back to replacement. Reconcile uncertain outcomes before retry. Clean up only an identified operation-owned temporary file on the approved mount.
- Strict preview cannot become apply, invoke a potentially mutating query or create persistent state. Require explicit authorization before implementing any destructive capability. Apply requires a confirmed, revalidated plan. Reject a changed path, mount, project, protected descendant or active-build state. A process snapshot alone cannot guarantee inactivity.
- Pin the Docker context and recheck endpoint, daemon identity, volume identity and associations. A Unix socket can be forwarded. Uncertain locality blocks the action. Require separate typed approval for volumes.
- Future configuration writes must validate ownership and ancestors, detect concurrent changes, use private same-directory temporary files, check sync and close, replace only the authorized settings file atomically and report uncertain durability. No persistence is authorized for Phase 1.

## Phase 2 network boundary

Local discovery reads OS interfaces and local route tables only. Never probe a destination or infer connectivity, Wi-Fi or VPN identity from a name, flag or route. Route candidates describe default routes, not per-destination policy.

Only an explicit true `network ip --public` or `--all` authorizes one HTTPS GET to the selected [ipify endpoint](https://www.ipify.org/). The service sees the egress IP. A proxy, VPN or NAT may change the address reported. Availability and third-party retention are outside the application's control. The transport verifies certificates and hostnames, applies a positive deadline through the body read and accepts at most 128 body bytes with overflow detection. It accepts one public address in the expected family. It refuses redirects and compression, stores no cookies and performs no application retries or provider fallback.

Requested output contains sensitive addresses and interface information. Protect redirected stdout and terminal history. The application never persists results. Never log addresses, interface names, provider or proxy URLs, credentials, raw errors, response bodies or arguments. Use fixed diagnostics and escape untrusted names in human output.

Public IP validation rejects scoped or IPv4-mapped IPv6 literals before normalization. The conservative classifier uses the [IPv4](https://www.iana.org/assignments/iana-ipv4-special-registry/iana-ipv4-special-registry.xhtml) and [IPv6](https://www.iana.org/assignments/iana-ipv6-special-registry/iana-ipv6-special-registry.xhtml) special-purpose registries. It excludes special blocks including anycast exceptions, and only considers ordinary IPv6 unicast within 2000::/3. Revisit the static prefix policy as allocations evolve. Local mapped addresses are normalized to IPv4 with the matching prefix width.

### Proxy syntax in v0.2.1

The first nonempty value of `HTTPS_PROXY`, then `https_proxy`, must meet the following rules. Set these variables before starting the CLI. [Go caches proxy selection](https://pkg.go.dev/net/http#ProxyFromEnvironment) within a process.

- Use `[scheme://][user[:password]@]host[:port][/]`. Supported schemes are `http`, `https`, `socks5` and `socks5h`. Omitting the scheme implies HTTP. Explicit ports are decimal from 1 through 65535. Omitted ports use Go's scheme defaults.
- Use an ASCII DNS hostname, canonical dotted-decimal IPv4 or bracketed IPv6. A hostname may have one trailing dot. Use ASCII labels of 1–63 letters, digits or hyphens, with no leading or trailing hyphen and at most 253 characters overall before the trailing dot. Use ASCII IDN encodings for international names. Ambiguous numeric forms are rejected. Encode the IPv6 zone separator as `%25`. Zone names use ASCII letters, digits, hyphens, underscores or dots.
- Use URL-encoded credentials with a nonempty username. Escape reserved delimiters such as `@` in passwords. Decoded credentials must be valid UTF-8 without control characters. A username cannot contain a colon. Only use trusted proxies. An HTTP proxy can receive proxy credentials over a cleartext connection even though the provider request uses TLS.
- Only an optional literal root slash may follow the authority. Paths, queries, fragments, empty query or fragment delimiters, and malformed escapes are rejected. A proxy root slash does not relax the exact [provider allowlist](CONFIGURATION.md).

An invalid selected proxy fails before dialing or applying exclusions, even with a matching exclusion. For valid settings Go applies `NO_PROXY` or `no_proxy` normally. A proxy connection or authentication failure never triggers a direct retry. Invalid syntax and a rejected CONNECT produce only the fixed request failure. A failed TLS handshake with the proxy or the provider produces the fixed TLS failure. A per-request [handshake callback](https://pkg.go.dev/net/http/httptrace#ClientTrace) records only a failure flag. Parent cancellation and lookup timeouts take precedence.

## Phase 3 filesystem boundary

The [Safe Copy contract](SAFE_COPY.md) governs identity, trust, capability validation, publication, cleanup, cancellation and untrusted manifests. The production package performs observations only. Unknown ACL or driver evidence blocks authorization. Keep identifiers in memory. Never run [image experiments](PHASE_3_LAB.md) under ordinary tests, CI or without separate owner approval.

An omitted security attribute, an empty ACL and explicit ACL absence are distinct. Only positive absence can satisfy the [current ACL check](SAFE_COPY.md#security-evidence). Retained descriptors and repeated name checks cannot defeat arbitrary same-user interference. The [revised laboratory](PHASE_3_LAB.md) remains on hold. Its private approval and commitment must stay outside published reports. Neither can replace current object, driver, isolation or detachment evidence. Preserve uncertain resources.
