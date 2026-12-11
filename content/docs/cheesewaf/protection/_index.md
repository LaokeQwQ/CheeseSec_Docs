---
title: Security Protection Policies
linkTitle: Protection
weight: 60
description: Complete guide to the AST semantic engine, custom regex rules, IP/GeoIP filtering, bot challenges, sharded sliding-window counter rate limits, ACLs, and block pages.
---

CheeseWAF provides a defense-in-depth architecture spanning from network-level controls to application semantic analysis. Baseline protection policies are defined globally in `protection` and `protection.policy`, with support for granular per-site overrides via `sites[].waf.protection_policy`.

{{< cards >}}
{{< card title="AST Semantic Engine" link="/docs/cheesewaf/protection/semantic/" >}}
Recursive parameter decoding, abstract syntax tree analysis, engine toggles, and analysis budget control.
{{< /card >}}
{{< card title="Custom Regex Rules" link="/docs/cheesewaf/protection/custom-rules/" >}}
High-performance regular expression matching on URIs, headers, and parameters with priority ordering.
{{< /card >}}
{{< card title="IP, GeoIP & Fingerprints" link="/docs/cheesewaf/protection/ip-geo-fingerprint/" >}}
IP access lists, ISO GeoIP country restrictions, threat intelligence synchronization, and client soft-fingerprinting.
{{< /card >}}
{{< card title="Bot Challenges & CAPTCHA" link="/docs/cheesewaf/protection/bot-captcha/" >}}
Silent JavaScript challenges, PoW (Altcha), interactive slider/image CAPTCHAs, and waiting room scheduling.
{{< /card >}}
{{< card title="Rate Limiting" link="/docs/cheesewaf/protection/ratelimit/" >}}
High-performance sharded sliding-window counter rate limiting on the Data Plane with queue and drop actions.
{{< /card >}}
{{< card title="Access Control Lists (ACL)" link="/docs/cheesewaf/protection/acl/" >}}
Low-overhead linear rule evaluation based on HTTP methods, URI prefixes, and request headers.
{{< /card >}}
{{< card title="Block Response Pages" link="/docs/cheesewaf/protection/block-page/" >}}
Pre-built modern block templates, custom HTML branding upload, and Trace ID request tracking.
{{< /card >}}
{{< /cards >}}
