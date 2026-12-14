# Challenges

Gopher Bazaar contains **20 intentional vulnerabilities**. Each has an ID (`GB-xx`), an OWASP Top 10 (2021) category, a CWE, and a difficulty. Seven of them reward you with a flag in the format `BAZAAR{...}`; the rest are confirmed by observable behaviour (a popup, an admin session, command output, etc.).

Hints are hidden behind collapsible sections; open them one at a time. Full write-ups, including **how to fix each bug**, are in [`../solutions/README.md`](../solutions/README.md).

The same list is served by the app at `/challenges` and as JSON at `/challenges?format=json`.

## Seed accounts

| Username | Password | Role |
|---|---|---|
| `alice` | `alice123` | user |
| `bob` | `bob123` | user |
| `admin` | *(that's for you to find out)* | admin |

You can also register your own accounts. New accounts get $100 store credit.

## Overview

| ID | Title | OWASP 2021 | CWE | Difficulty | Flag |
|---|---|---|---|---|---|
| GB-01 | Reflected XSS in product search | A03 Injection | CWE-79 | 🟢 easy | |
| GB-02 | Stored XSS in product reviews | A03 Injection | CWE-79 | 🟢 easy | |
| GB-03 | Username enumeration, no brute-force protection | A07 Auth Failures | CWE-204 | 🟢 easy | |
| GB-04 | IDOR on order details | A01 Broken Access Control | CWE-639 | 🟢 easy | 🚩 |
| GB-05 | Excessive data exposure in user API | A01 Broken Access Control | CWE-200 | 🟢 easy | 🚩 |
| GB-06 | Unsalted MD5 password hashes | A02 Cryptographic Failures | CWE-916 | 🟢 easy | |
| GB-07 | Path traversal in invoice download | A01 Broken Access Control | CWE-22 | 🟢 easy | 🚩 |
| GB-08 | Open redirect after logout | A01 Broken Access Control | CWE-601 | 🟢 easy | |
| GB-09 | NoSQL injection login bypass | A03 Injection | CWE-943 | 🟠 medium | |
| GB-10 | NoSQL filter override exposes hidden products | A03 Injection | CWE-943 | 🟠 medium | 🚩 |
| GB-11 | Mass assignment privilege escalation | A01 Broken Access Control | CWE-915 | 🟠 medium | |
| GB-12 | Negative quantity business-logic flaw | A04 Insecure Design | CWE-840 | 🟠 medium | 🚩 |
| GB-13 | Weak JWT signing secret | A02 Cryptographic Failures | CWE-521 | 🟠 medium | |
| GB-14 | SSRF in image preview | A10 SSRF | CWE-918 | 🟠 medium | 🚩 |
| GB-15 | OS command injection in admin diagnostics | A03 Injection | CWE-78 | 🟠 medium | |
| GB-16 | Debug endpoint and verbose errors | A05 Security Misconfiguration | CWE-215 | 🟢 easy | |
| GB-17 | JWT `none` algorithm accepted | A02 Cryptographic Failures | CWE-347 | 🔴 hard | |
| GB-18 | Predictable password reset token | A07 Auth Failures | CWE-330 | 🔴 hard | |
| GB-19 | Race condition on single-use coupon | A04 Insecure Design | CWE-362 | 🔴 hard | |
| GB-20 | CORS reflects any origin with credentials | A05 Security Misconfiguration | CWE-942 | 🟠 medium | |

Reaching the admin panel by any route also shows a bonus flag.

---

## GB-01 · Reflected XSS in product search
**Goal:** make the search page execute JavaScript of your choice.
<details><summary>Hint 1</summary>Look closely at the heading on the results page. What happens to the characters you type?</details>
<details><summary>Hint 2</summary>Go's <code>html/template</code> escapes by default, unless a value is explicitly marked as trusted HTML.</details>

## GB-02 · Stored XSS in product reviews
**Goal:** leave a review that runs JavaScript for every visitor of the product page.
<details><summary>Hint 1</summary>The review form says "basic HTML formatting allowed". How is that implemented?</details>
<details><summary>Hint 2</summary>The session cookie is not <code>HttpOnly</code>.</details>

## GB-03 · Username enumeration
**Goal:** build a list of valid usernames without logging in.
<details><summary>Hint</summary>Compare the error messages for a username that exists and one that does not. Is anything stopping you from trying a thousand passwords?</details>

## GB-04 · IDOR on order details 🚩
**Goal:** read an order that belongs to someone else.
<details><summary>Hint</summary>Order numbers are sequential. Where did the first order number come from?</details>

## GB-05 · Excessive data exposure 🚩
**Goal:** read the admin's private note.
<details><summary>Hint 1</summary>There is a user API that takes an ID. You need the admin's ID.</details>
<details><summary>Hint 2</summary>Reviews are public, and the JSON version of them says a bit more than the HTML one.</details>

## GB-06 · Unsalted MD5
**Goal:** recover the admin's plaintext password.
<details><summary>Hint</summary>Once you have a hash (see GB-05), how long does a common wordlist take against MD5?</details>

## GB-07 · Path traversal 🚩
**Goal:** read a file outside the invoice directory. There is a flag in <code>data/secret/</code>.
<details><summary>Hint</summary>The invoice link takes a file name. What does <code>filepath.Join</code> do with <code>..</code>?</details>

## GB-08 · Open redirect
**Goal:** craft a link on the shop's domain that lands the victim on a site you control.
<details><summary>Hint</summary>Look at where the "Log out" link sends you afterwards.</details>

## GB-09 · NoSQL injection login bypass
**Goal:** log in as <code>admin</code> without knowing the password.
<details><summary>Hint 1</summary>The HTML form and the JSON API (<code>POST /api/login</code>) are implemented differently.</details>
<details><summary>Hint 2</summary>JSON values do not have to be strings. MongoDB has query operators such as <code>$ne</code>.</details>

## GB-10 · Hidden products 🚩
**Goal:** list a product that is not meant to be public.
<details><summary>Hint</summary><code>GET /api/products</code> accepts a JSON <code>filter</code> parameter. How is it combined with the server's own filter?</details>

## GB-11 · Mass assignment
**Goal:** become an administrator using only your own account.
<details><summary>Hint</summary>The profile form sends email and address. What happens if you send another field that exists on the user document?</details>

## GB-12 · Negative quantity 🚩
**Goal:** buy the $1,000,000 Golden Gopher Statue.
<details><summary>Hint 1</summary>The quantity field has <code>min="1"</code>. Who enforces that?</details>
<details><summary>Hint 2</summary>What is the total of an order with a negative quantity, and what happens to your balance?</details>

## GB-13 · Weak JWT secret
**Goal:** forge a valid admin session token.
<details><summary>Hint</summary>The session cookie is an HS256 JWT. Try cracking it offline (e.g. <code>hashcat -m 16500</code>) with a common wordlist.</details>

## GB-14 · SSRF 🚩
**Goal:** read the internal metadata service at <code>/internal/metadata</code>, which refuses non-local clients.
<details><summary>Hint</summary>Something in the API fetches URLs on your behalf, from the server's own network position.</details>

## GB-15 · Command injection
**Goal:** run an arbitrary command on the server. Requires admin (GB-09, GB-11, GB-13 or GB-17).
<details><summary>Hint</summary>The diagnostics tool "pings" a host. How do you think it calls <code>ping</code>?</details>

## GB-16 · Debug endpoint
**Goal:** find the application's secrets without exploiting any code.
<details><summary>Hint</summary>Developers often leave <code>/debug/...</code> routes enabled. Error pages may also be chatty.</details>

## GB-17 · JWT `alg: none`
**Goal:** become admin without knowing the signing secret.
<details><summary>Hint</summary>Who decides which algorithm is used to verify the token: the server or the token?</details>

## GB-18 · Predictable reset token
**Goal:** take over another user's account through the password reset flow.
<details><summary>Hint 1</summary>No e-mail is ever sent, so you have to compute the token yourself.</details>
<details><summary>Hint 2</summary>The token is a hash of something you know and something you can estimate closely. The HTTP <code>Date</code> header helps.</details>

## GB-19 · Coupon race
**Goal:** use the single-use coupon <code>GOPHER50</code> more than once on the same account.
<details><summary>Hint</summary>Single requests are correctly rejected. What about several sent at the same moment?</details>

## GB-20 · CORS misconfiguration
**Goal:** show that a page on another origin can read a logged-in user's API data.
<details><summary>Hint</summary>Send an <code>Origin</code> header to any <code>/api/</code> route and read the response headers.</details>
