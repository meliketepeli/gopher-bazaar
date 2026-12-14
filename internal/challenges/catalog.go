// Package challenges is the machine-readable catalogue of intentional vulnerabilities.
// Keep it in sync with docs/CHALLENGES.md.
package challenges

// Challenge describes one intentional vulnerability.
type Challenge struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	OWASP      string `json:"owasp"`
	CWE        string `json:"cwe"`
	Difficulty string `json:"difficulty"`
	Location   string `json:"location"`
	HasFlag    bool   `json:"has_flag"`
}

// All lists every challenge.
var All = []Challenge{
	{"GB-01", "Reflected XSS in product search", "A03:2021 Injection", "CWE-79", "easy", "GET /search?q=", false},
	{"GB-02", "Stored XSS in product reviews", "A03:2021 Injection", "CWE-79", "easy", "POST /products/{slug}/reviews", false},
	{"GB-03", "Username enumeration and no brute-force protection", "A07:2021 Identification and Authentication Failures", "CWE-204", "easy", "POST /login", false},
	{"GB-04", "IDOR on order details", "A01:2021 Broken Access Control", "CWE-639", "easy", "GET /orders/{number}", true},
	{"GB-05", "Excessive data exposure in user API", "A01:2021 Broken Access Control", "CWE-200", "easy", "GET /api/users/{id}", true},
	{"GB-06", "Unsalted MD5 password hashes", "A02:2021 Cryptographic Failures", "CWE-916", "easy", "internal/auth/password.go", false},
	{"GB-07", "Path traversal in invoice download", "A01:2021 Broken Access Control", "CWE-22", "easy", "GET /invoices/download?file=", true},
	{"GB-08", "Open redirect after logout", "A01:2021 Broken Access Control", "CWE-601", "easy", "GET /logout?next=", false},
	{"GB-09", "NoSQL injection login bypass", "A03:2021 Injection", "CWE-943", "medium", "POST /api/login", false},
	{"GB-10", "NoSQL filter override exposes hidden products", "A03:2021 Injection", "CWE-943", "medium", "GET /api/products?filter=", true},
	{"GB-11", "Mass assignment privilege escalation", "A01:2021 Broken Access Control", "CWE-915", "medium", "POST /profile, POST /api/profile", false},
	{"GB-12", "Negative quantity business-logic flaw", "A04:2021 Insecure Design", "CWE-840", "medium", "POST /checkout, POST /api/checkout", true},
	{"GB-13", "Weak JWT signing secret", "A02:2021 Cryptographic Failures", "CWE-521", "medium", "session cookie", false},
	{"GB-14", "Server-side request forgery in image preview", "A10:2021 SSRF", "CWE-918", "medium", "POST /api/image-preview", true},
	{"GB-15", "OS command injection in admin diagnostics", "A03:2021 Injection", "CWE-78", "medium", "POST /admin/diagnostics", false},
	{"GB-16", "Debug endpoint and verbose errors", "A05:2021 Security Misconfiguration", "CWE-215", "easy", "GET /debug/config", false},
	{"GB-17", "JWT 'none' algorithm accepted", "A02:2021 Cryptographic Failures", "CWE-347", "hard", "internal/auth/jwt.go", false},
	{"GB-18", "Predictable password reset token", "A07:2021 Identification and Authentication Failures", "CWE-330", "hard", "POST /forgot, POST /reset", false},
	{"GB-19", "Race condition on single-use coupon", "A04:2021 Insecure Design", "CWE-362", "hard", "POST /api/checkout (coupon GOPHER50)", false},
	{"GB-20", "CORS reflects any origin with credentials", "A05:2021 Security Misconfiguration", "CWE-942", "medium", "all /api/* routes", false},
}
