package f1site

import "time"

// time duration
const (
	LOGIN_EVENT_TIMEOUT_DURATION = 20 * time.Second
	LOGOUT_TIMEOUT_DURATION      = 8 * time.Second
)

// endpoints
const (
	HOMEPAGE_URL = "https://www.formula1.com/"
	CONSENT_URL  = "https://www.formula1.com*"
	LOGIN_URL    = "https://account.formula1.com/#/en/login?redirect=https%3A%2F%2Fwww.formula1.com%2Fen&lead_source=web_f1core"
	LOGOUT_URL   = "https://account.formula1.com/#/en/logout?redirect=https%3A%2F%2Fwww.formula1.com%2Fen"

	TOKEN_URL       = "https://id.formula1.com/as/token"
	CUSTOM_HTML_URL = "https://id.formula1.com/davinci/connections/*/capabilities/customHTMLTemplate"
	REJECT_ALL_URL  = "https://consent.formula1.com/wrapper/v2/choice/reject-all*"
	GDPR_URL        = "https://consent.formula1.com/wrapper/v2/choice/gdpr*"
)

// selectors
var COOKIE_BANNER_SELECTORS = struct {
	I_FRAME            string
	ESSENTIAL_ONLY_BTN string
}{
	I_FRAME:            "iframe[src*='consent.formula1.com']",
	ESSENTIAL_ONLY_BTN: `//*[@id="notice"]/div[3]/button[1]`,
}

var LOGIN_FORM_SELECTORS = struct {
	EMAIL_INPUT    string
	PASSWORD_INPUT string
	SUBMIT_BTN     string
}{
	EMAIL_INPUT:    "#username",
	PASSWORD_INPUT: "#password",
	SUBMIT_BTN:     "#btnLogin",
}

// javascript
const (
	WAIT_COOKIE_EXISTS = `() => document.cookie.includes("user-metadata")`
	WAIT_COOKIE_GONE   = `() => !document.cookie.includes("user-metadata")`
)
