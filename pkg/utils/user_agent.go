package utils

import (
	"regexp"
	"strings"

	"github.com/divmora/otel-aws-log-processor/pkg/model"
)

// UserAgentInfo encapsulates extracted client, browser, engine, OS, device,
// and bot classification information parsed from HTTP User-Agent strings.
type UserAgentInfo struct {
	Original string

	// Browser / Client
	Name    string // Browser / client / tool name (e.g. "Chrome", "Firefox", "curl", "Googlebot")
	Version string // Browser / client version (e.g. "120.0.0.0", "7.68.0")

	// Rendering Engine
	EngineName    string // Rendering engine name (e.g. "Blink", "WebKit", "Gecko", "Trident", "Presto", "EdgeHTML")
	EngineVersion string // Rendering engine version (e.g. "537.36", "605.1.15", "109.0", "7.0")

	// Operating System
	OSName    string // Operating system name (e.g. "Windows", "macOS", "Linux", "iOS", "Android", "Chrome OS")
	OSVersion string // Operating system version (e.g. "10.0", "14.2.1", "13")

	// Device (standard categories: "desktop", "mobile", "tablet", "bot", "tool")
	Device      string // Device category
	DeviceModel string // Device model / hardware identifier if available (e.g. "iPhone", "iPad", "SM-S908B")

	// Bot Classification
	IsBot bool // true if the client is an automated crawler, search engine bot, or spider
}

var (
	// Browser / Client Patterns
	edgRegex       = regexp.MustCompile(`(?i)(?:Edg|Edge|EdgA|EdgiOS)/([0-9.]+)`)
	oprRegex       = regexp.MustCompile(`(?i)(?:OPR|Opera|OPT)/([0-9.]+)`)
	samsungRegex   = regexp.MustCompile(`(?i)SamsungBrowser/([0-9.]+)`)
	chromeRegex    = regexp.MustCompile(`(?i)(?:Chrome|CriOS)/([0-9.]+)`)
	firefoxRegex   = regexp.MustCompile(`(?i)(?:Firefox|FxiOS)/([0-9.]+)`)
	safariVerRegex = regexp.MustCompile(`(?i)Version/([0-9.]+).*Safari`)
	safariRawRegex = regexp.MustCompile(`(?i)Safari/([0-9.]+)`)
	msieRegex      = regexp.MustCompile(`(?i)MSIE\s+([0-9.]+)`)
	tridentRegex   = regexp.MustCompile(`(?i)Trident/.*rv:([0-9.]+)`)
	vivaldiRegex   = regexp.MustCompile(`(?i)Vivaldi/([0-9.]+)`)
	braveRegex     = regexp.MustCompile(`(?i)Brave/([0-9.]+)`)
	yaBrowserRegex = regexp.MustCompile(`(?i)YaBrowser/([0-9.]+)`)
	ucBrowserRegex = regexp.MustCompile(`(?i)UCBrowser/([0-9.]+)`)

	// Rendering Engine Patterns
	webkitRegex   = regexp.MustCompile(`(?i)AppleWebKit/([0-9.]+)`)
	geckoVerRegex = regexp.MustCompile(`(?i)rv:([0-9.]+)`)
	geckoRegex    = regexp.MustCompile(`(?i)Gecko/([0-9.]+)`)
	tridentVerReg = regexp.MustCompile(`(?i)Trident/([0-9.]+)`)
	edgeHTMLRegex = regexp.MustCompile(`(?i)Edge/([0-9.]+)`)
	prestoRegex   = regexp.MustCompile(`(?i)Presto/([0-9.]+)`)
	goannaRegex   = regexp.MustCompile(`(?i)Goanna/([0-9.]+)`)

	// Tools / HTTP Clients Patterns
	curlRegex        = regexp.MustCompile(`(?i)curl/([0-9.]+)`)
	wgetRegex        = regexp.MustCompile(`(?i)Wget/([0-9.]+)`)
	postmanRegex     = regexp.MustCompile(`(?i)PostmanRuntime/([0-9.]+)`)
	requestsRegex    = regexp.MustCompile(`(?i)python-requests/([0-9.]+)`)
	aiohttpRegex     = regexp.MustCompile(`(?i)aiohttp/([0-9.]+)`)
	goClientRegex    = regexp.MustCompile(`(?i)Go-http-client/([0-9.]+)`)
	javaRegex        = regexp.MustCompile(`(?i)Java/([0-9._]+)`)
	apacheHttpRegex  = regexp.MustCompile(`(?i)Apache-HttpClient/([0-9.]+)`)
	elbHealthRegex   = regexp.MustCompile(`(?i)ELB-HealthChecker/([0-9.]+)`)
	genericToolRegex = regexp.MustCompile(`^([A-Za-z0-9_-]+)/([0-9.]+)`)

	// Bot Patterns
	googlebotRegex   = regexp.MustCompile(`(?i)Googlebot(?:-[A-Za-z]+)?/([0-9.]+)`)
	bingbotRegex     = regexp.MustCompile(`(?i)bingbot/([0-9.]+)`)
	baiduspiderRegex = regexp.MustCompile(`(?i)baiduspider(?:-[a-z]+)?(?:\+v([0-9.]+))?`)
	yandexbotRegex   = regexp.MustCompile(`(?i)Yandex(?:Bot)?/([0-9.]+)`)
	duckduckbotRegex = regexp.MustCompile(`(?i)DuckDuckBot(?:-[A-Za-z]+)?/([0-9.]+)`)
	facebookRegex    = regexp.MustCompile(`(?i)(?:facebookexternalhit|facebot)/([0-9.]+)`)
	twitterbotRegex  = regexp.MustCompile(`(?i)Twitterbot/([0-9.]+)`)
	slackbotRegex    = regexp.MustCompile(`(?i)Slackbot(?:-[A-Za-z]+)?\s*([0-9.]+)`)
	applebotRegex    = regexp.MustCompile(`(?i)Applebot/([0-9.]+)`)
	linkedinbotRegex = regexp.MustCompile(`(?i)LinkedInBot/([0-9.]+)`)
	pinterestRegex   = regexp.MustCompile(`(?i)Pinterest(?:bot)?/([0-9.]+)`)
	discordbotRegex  = regexp.MustCompile(`(?i)Discordbot/([0-9.]+)`)
	telegrambotRegex = regexp.MustCompile(`(?i)TelegramBot(?:/([0-9.]+))?`)
	whatsappRegex    = regexp.MustCompile(`(?i)WhatsApp(?:/([0-9.]+))?`)
	skypeRegex       = regexp.MustCompile(`(?i)SkypeUriPreview/([0-9.]+)`)
	slurpRegex       = regexp.MustCompile(`(?i)Slurp/([0-9.]+)`)
	sogouRegex       = regexp.MustCompile(`(?i)Sogou(?:\s+web\s+spider)?(?:/([0-9.]+))?`)
	exabotRegex      = regexp.MustCompile(`(?i)Exabot/([0-9.]+)`)
	iaArchiverRegex  = regexp.MustCompile(`(?i)ia_archiver(?:/([0-9.]+))?`)
	semrushRegex     = regexp.MustCompile(`(?i)SemrushBot(?:/([0-9.]+))?`)
	ahrefsRegex      = regexp.MustCompile(`(?i)AhrefsBot/([0-9.]+)`)
	mj12Regex        = regexp.MustCompile(`(?i)MJ12bot/v?([0-9.]+)`)
	dotbotRegex      = regexp.MustCompile(`(?i)DotBot/([0-9.]+)`)
	bytespiderRegex  = regexp.MustCompile(`(?i)Bytespider(?:/([0-9.]+))?`)
	amazonbotRegex   = regexp.MustCompile(`(?i)Amazonbot/([0-9.]+)`)
	gptbotRegex      = regexp.MustCompile(`(?i)GPTBot/([0-9.]+)`)
	chatgptRegex     = regexp.MustCompile(`(?i)ChatGPT-User/([0-9.]+)`)
	claudebotRegex   = regexp.MustCompile(`(?i)ClaudeBot/([0-9.]+)`)
	perplexityRegex  = regexp.MustCompile(`(?i)PerplexityBot/([0-9.]+)`)

	// OS Patterns
	winVerRegex       = regexp.MustCompile(`(?i)Windows NT ([0-9.]+)`)
	macVerRegex       = regexp.MustCompile(`(?i)Mac OS X ([0-9_.]+)`)
	iosVerRegex       = regexp.MustCompile(`(?i)(?:iPhone OS|CPU OS|CPU iPhone OS) ([0-9_.]+)`)
	androidRegex      = regexp.MustCompile(`(?i)Android(?:[ -]([0-9.]+))?`)
	androidModelRegex = regexp.MustCompile(`(?i)Android[^;)]*;\s*([^;)]+)`)
	crosRegex         = regexp.MustCompile(`(?i)CrOS [^ ]+ ([0-9.]+)`)
)

// ParseUserAgent extracts structured client, browser, engine, OS, device, and bot
// information from a raw User-Agent header string.
func ParseUserAgent(ua string) *UserAgentInfo {
	ua = strings.TrimSpace(ua)
	if ua == "" || ua == "-" {
		return nil
	}

	info := &UserAgentInfo{Original: ua}
	lowerUA := strings.ToLower(ua)

	// 1. Identify Bots / Crawlers / Spiders
	parseBot(ua, lowerUA, info)

	// 2. Identify AWS Infrastructure & HTTP Clients / Tools (if not already a known bot)
	if info.Name == "" {
		parseTools(ua, lowerUA, info)
	}

	// 3. Identify Standard Web Browsers (in priority order to handle user-agent masquerading)
	if info.Name == "" {
		parseBrowsers(ua, lowerUA, info)
	}

	// 4. Identify Operating System and Hardware Model
	parseOSAndDevice(ua, lowerUA, info)

	// 5. Identify Rendering Engine (Blink, WebKit, Gecko, Trident, Presto, EdgeHTML)
	info.EngineName, info.EngineVersion = detectEngine(ua, lowerUA, info.OSName, info.Name)

	// 6. Finalize Device Category ("desktop", "mobile", "tablet", "bot", "tool")
	finalizeDeviceCategory(lowerUA, info)

	return info
}

func parseBot(ua, lowerUA string, info *UserAgentInfo) {
	switch {
	case strings.Contains(lowerUA, "googlebot"):
		info.Name = "Googlebot"
		info.IsBot = true
		info.Device = "bot"
		if m := googlebotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "bingbot"):
		info.Name = "Bingbot"
		info.IsBot = true
		info.Device = "bot"
		if m := bingbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "baiduspider"):
		info.Name = "Baiduspider"
		info.IsBot = true
		info.Device = "bot"
		if m := baiduspiderRegex.FindStringSubmatch(ua); len(m) > 1 && m[1] != "" {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "yandexbot") || strings.Contains(lowerUA, "yandex.com/bots"):
		info.Name = "YandexBot"
		info.IsBot = true
		info.Device = "bot"
		if m := yandexbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "duckduckbot"):
		info.Name = "DuckDuckBot"
		info.IsBot = true
		info.Device = "bot"
		if m := duckduckbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "facebookexternalhit") || strings.Contains(lowerUA, "facebot"):
		info.Name = "FacebookBot"
		info.IsBot = true
		info.Device = "bot"
		if m := facebookRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "twitterbot"):
		info.Name = "Twitterbot"
		info.IsBot = true
		info.Device = "bot"
		if m := twitterbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "slackbot"):
		info.Name = "Slackbot"
		info.IsBot = true
		info.Device = "bot"
		if m := slackbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "applebot"):
		info.Name = "Applebot"
		info.IsBot = true
		info.Device = "bot"
		if m := applebotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "linkedinbot"):
		info.Name = "LinkedInBot"
		info.IsBot = true
		info.Device = "bot"
		if m := linkedinbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "pinterestbot") || strings.Contains(lowerUA, "pinterest.com/bot"):
		info.Name = "PinterestBot"
		info.IsBot = true
		info.Device = "bot"
		if m := pinterestRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "discordbot"):
		info.Name = "Discordbot"
		info.IsBot = true
		info.Device = "bot"
		if m := discordbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "telegrambot"):
		info.Name = "TelegramBot"
		info.IsBot = true
		info.Device = "bot"
		if m := telegrambotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "whatsapp"):
		info.Name = "WhatsApp"
		info.IsBot = true
		info.Device = "bot"
		if m := whatsappRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "skypeuripreview"):
		info.Name = "SkypeUriPreview"
		info.IsBot = true
		info.Device = "bot"
		if m := skypeRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "slurp"):
		info.Name = "Yahoo! Slurp"
		info.IsBot = true
		info.Device = "bot"
		if m := slurpRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "sogou") && strings.Contains(lowerUA, "spider"):
		info.Name = "Sogou"
		info.IsBot = true
		info.Device = "bot"
		if m := sogouRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "exabot"):
		info.Name = "Exabot"
		info.IsBot = true
		info.Device = "bot"
		if m := exabotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "ia_archiver"):
		info.Name = "ia_archiver"
		info.IsBot = true
		info.Device = "bot"
		if m := iaArchiverRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "semrushbot"):
		info.Name = "SemrushBot"
		info.IsBot = true
		info.Device = "bot"
		if m := semrushRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "ahrefsbot"):
		info.Name = "AhrefsBot"
		info.IsBot = true
		info.Device = "bot"
		if m := ahrefsRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "mj12bot"):
		info.Name = "MJ12bot"
		info.IsBot = true
		info.Device = "bot"
		if m := mj12Regex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "dotbot"):
		info.Name = "DotBot"
		info.IsBot = true
		info.Device = "bot"
		if m := dotbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "bytespider"):
		info.Name = "ByteSpider"
		info.IsBot = true
		info.Device = "bot"
		if m := bytespiderRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "amazonbot"):
		info.Name = "Amazonbot"
		info.IsBot = true
		info.Device = "bot"
		if m := amazonbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "gptbot"):
		info.Name = "GPTBot"
		info.IsBot = true
		info.Device = "bot"
		if m := gptbotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "chatgpt-user"):
		info.Name = "ChatGPT-User"
		info.IsBot = true
		info.Device = "bot"
		if m := chatgptRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "claudebot"):
		info.Name = "ClaudeBot"
		info.IsBot = true
		info.Device = "bot"
		if m := claudebotRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	case strings.Contains(lowerUA, "perplexitybot"):
		info.Name = "PerplexityBot"
		info.IsBot = true
		info.Device = "bot"
		if m := perplexityRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	default:
		// Generic heuristic for crawlers/spiders
		if strings.Contains(lowerUA, "bot") ||
			strings.Contains(lowerUA, "spider") ||
			strings.Contains(lowerUA, "crawler") ||
			strings.Contains(lowerUA, "crawl/") ||
			strings.Contains(lowerUA, "scraper") {
			info.IsBot = true
			info.Device = "bot"
			if m := genericToolRegex.FindStringSubmatch(ua); len(m) > 2 && !strings.EqualFold(m[1], "mozilla") {
				info.Name = m[1]
				info.Version = m[2]
			}
		}
	}
}

func parseTools(ua, lowerUA string, info *UserAgentInfo) {
	if strings.Contains(lowerUA, "elb-healthchecker") {
		info.Name = "ELB-HealthChecker"
		info.Device = "tool"
		if m := elbHealthRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	} else if strings.Contains(lowerUA, "amazon cloudfront") {
		info.Name = "Amazon CloudFront"
		info.Device = "tool"
	} else if m := curlRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "curl"
		info.Version = m[1]
		info.Device = "tool"
	} else if m := wgetRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Wget"
		info.Version = m[1]
		info.Device = "tool"
	} else if m := postmanRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Postman"
		info.Version = m[1]
		info.Device = "tool"
	} else if m := requestsRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "python-requests"
		info.Version = m[1]
		info.Device = "tool"
	} else if m := aiohttpRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "aiohttp"
		info.Version = m[1]
		info.Device = "tool"
	} else if m := goClientRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Go-http-client"
		info.Version = m[1]
		info.Device = "tool"
	} else if m := apacheHttpRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Apache-HttpClient"
		info.Version = m[1]
		info.Device = "tool"
	} else if m := javaRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Java"
		info.Version = m[1]
		info.Device = "tool"
	}
}

func parseBrowsers(ua, lowerUA string, info *UserAgentInfo) {
	if m := edgRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Edge"
		info.Version = m[1]
	} else if m := oprRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Opera"
		info.Version = m[1]
	} else if m := samsungRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Samsung Internet"
		info.Version = m[1]
	} else if m := vivaldiRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Vivaldi"
		info.Version = m[1]
	} else if m := yaBrowserRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Yandex Browser"
		info.Version = m[1]
	} else if m := ucBrowserRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "UC Browser"
		info.Version = m[1]
	} else if m := braveRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Brave"
		info.Version = m[1]
	} else if m := chromeRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Chrome"
		info.Version = m[1]
	} else if m := firefoxRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Firefox"
		info.Version = m[1]
	} else if m := safariVerRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Safari"
		info.Version = m[1]
	} else if strings.Contains(ua, "Safari/") {
		info.Name = "Safari"
		if m := safariRawRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
	} else if m := msieRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Internet Explorer"
		info.Version = m[1]
	} else if m := tridentRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.Name = "Internet Explorer"
		info.Version = m[1]
	} else if m := genericToolRegex.FindStringSubmatch(ua); len(m) > 2 && !strings.EqualFold(m[1], "mozilla") {
		// Generic fallback for CustomClient/1.0
		info.Name = m[1]
		info.Version = m[2]
		info.Device = "tool"
	}
}

func parseOSAndDevice(ua, lowerUA string, info *UserAgentInfo) {
	if m := winVerRegex.FindStringSubmatch(ua); len(m) > 1 {
		info.OSName = "Windows"
		info.OSVersion = m[1]
		info.DeviceModel = "PC"
		if info.Device == "" {
			info.Device = "desktop"
		}
	} else if strings.Contains(ua, "iPhone") {
		info.OSName = "iOS"
		info.DeviceModel = "iPhone"
		if info.Device == "" {
			info.Device = "mobile"
		}
		if m := iosVerRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.OSVersion = strings.ReplaceAll(m[1], "_", ".")
		}
	} else if strings.Contains(ua, "iPad") {
		info.OSName = "iOS"
		info.DeviceModel = "iPad"
		if info.Device == "" {
			info.Device = "tablet"
		}
		if m := iosVerRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.OSVersion = strings.ReplaceAll(m[1], "_", ".")
		}
	} else if strings.Contains(ua, "iPod") {
		info.OSName = "iOS"
		info.DeviceModel = "iPod"
		if info.Device == "" {
			info.Device = "mobile"
		}
		if m := iosVerRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.OSVersion = strings.ReplaceAll(m[1], "_", ".")
		}
	} else if strings.Contains(ua, "Macintosh") || strings.Contains(ua, "Mac OS X") {
		info.OSName = "macOS"
		info.DeviceModel = "Macintosh"
		if info.Device == "" {
			info.Device = "desktop"
		}
		if m := macVerRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.OSVersion = strings.ReplaceAll(m[1], "_", ".")
		}
	} else if m := androidRegex.FindStringSubmatch(ua); len(m) > 0 {
		info.OSName = "Android"
		if len(m) > 1 && m[1] != "" {
			info.OSVersion = m[1]
		}
		// Extract device model if available (e.g. Android 13; SM-S908B)
		if modelMatch := androidModelRegex.FindStringSubmatch(ua); len(modelMatch) > 1 {
			modelStr := strings.TrimSpace(modelMatch[1])
			if idx := strings.Index(modelStr, "Build"); idx > 0 {
				modelStr = strings.TrimSpace(modelStr[:idx])
			}
			info.DeviceModel = strings.TrimRight(modelStr, "; ")
		}
		if info.Device == "" {
			if strings.Contains(lowerUA, "mobile") {
				info.Device = "mobile"
			} else {
				info.Device = "tablet"
			}
		}
	} else if strings.Contains(ua, "CrOS") {
		info.OSName = "Chrome OS"
		if m := crosRegex.FindStringSubmatch(ua); len(m) > 1 {
			info.OSVersion = m[1]
		}
		info.DeviceModel = "PC"
		if info.Device == "" {
			info.Device = "desktop"
		}
	} else if strings.Contains(ua, "Linux") || strings.Contains(ua, "X11") {
		info.OSName = "Linux"
		info.DeviceModel = "PC"
		if info.Device == "" {
			info.Device = "desktop"
		}
	}
}

// detectEngine extracts the rendering engine name and version from the user agent.
func detectEngine(ua, lowerUA, osName, clientName string) (string, string) {
	// 1. EdgeHTML (Legacy Edge <= 18)
	if strings.Contains(lowerUA, "edge/") && !strings.Contains(lowerUA, "edg/") {
		if m := edgeHTMLRegex.FindStringSubmatch(ua); len(m) > 1 {
			return "EdgeHTML", m[1]
		}
	}

	// 2. Trident (MSIE)
	if m := tridentVerReg.FindStringSubmatch(ua); len(m) > 1 {
		return "Trident", m[1]
	}

	// 3. Blink vs WebKit
	if m := webkitRegex.FindStringSubmatch(ua); len(m) > 1 {
		webkitVer := m[1]
		// On iOS, all browsers are restricted to WebKit
		if osName == "iOS" {
			return "WebKit", webkitVer
		}

		// On non-iOS, modern Chromium-based browsers use Blink
		if strings.Contains(lowerUA, "chrome/") ||
			strings.Contains(lowerUA, "crios/") ||
			strings.Contains(lowerUA, "edg/") ||
			strings.Contains(lowerUA, "opr/") ||
			strings.Contains(lowerUA, "samsungbrowser/") ||
			strings.Contains(lowerUA, "vivaldi/") ||
			strings.Contains(lowerUA, "brave/") ||
			clientName == "Chrome" ||
			clientName == "Edge" ||
			clientName == "Opera" ||
			clientName == "Samsung Internet" {
			return "Blink", webkitVer
		}

		// Safari on macOS and other WebKit clients
		return "WebKit", webkitVer
	}

	// 4. Gecko (Firefox, etc.)
	if strings.Contains(lowerUA, "gecko/") {
		engineVer := ""
		if m := geckoVerRegex.FindStringSubmatch(ua); len(m) > 1 {
			engineVer = m[1]
		} else if m := geckoRegex.FindStringSubmatch(ua); len(m) > 1 {
			engineVer = m[1]
		}
		return "Gecko", engineVer
	}

	// 5. Presto (Opera <= 12)
	if m := prestoRegex.FindStringSubmatch(ua); len(m) > 1 {
		return "Presto", m[1]
	}

	// 6. Goanna
	if m := goannaRegex.FindStringSubmatch(ua); len(m) > 1 {
		return "Goanna", m[1]
	}

	return "", ""
}

func finalizeDeviceCategory(lowerUA string, info *UserAgentInfo) {
	if info.Device != "" {
		return
	}

	if info.IsBot {
		info.Device = "bot"
		return
	}

	if strings.Contains(lowerUA, "mobile") || strings.Contains(lowerUA, "phone") {
		info.Device = "mobile"
	} else if strings.Contains(lowerUA, "tablet") || strings.Contains(lowerUA, "pad") {
		info.Device = "tablet"
	} else if info.OSName == "Windows" || info.OSName == "macOS" || info.OSName == "Linux" || info.OSName == "Chrome OS" {
		info.Device = "desktop"
	}
}

// EnrichUserAgentAttributes parses the user agent string and appends standard OpenTelemetry
// semantic convention attributes for Browser, Engine, OS, Device, and Bot detection to attrs.
func EnrichUserAgentAttributes(attrs *[]model.OTelAttribute, ua string) {
	info := ParseUserAgent(ua)
	if info == nil {
		return
	}

	// Browser / Client Name & Version
	if info.Name != "" {
		model.AddAttr(attrs, "user_agent.name", info.Name)
		model.AddAttr(attrs, "browser.name", info.Name)
	}
	if info.Version != "" {
		model.AddAttr(attrs, "user_agent.version", info.Version)
		model.AddAttr(attrs, "browser.version", info.Version)
	}

	// Rendering Engine
	if info.EngineName != "" {
		model.AddAttr(attrs, "user_agent.engine.name", info.EngineName)
		model.AddAttr(attrs, "engine.name", info.EngineName)
	}
	if info.EngineVersion != "" {
		model.AddAttr(attrs, "user_agent.engine.version", info.EngineVersion)
		model.AddAttr(attrs, "engine.version", info.EngineVersion)
	}

	// Operating System Name & Version
	if info.OSName != "" {
		model.AddAttr(attrs, "user_agent.os.name", info.OSName)
		model.AddAttr(attrs, "os.name", info.OSName)
	}
	if info.OSVersion != "" {
		model.AddAttr(attrs, "user_agent.os.version", info.OSVersion)
		model.AddAttr(attrs, "os.version", info.OSVersion)
	}

	// Device (standard categories: desktop, mobile, tablet, bot, tool)
	if info.Device != "" {
		model.AddAttr(attrs, "device.name", info.Device)
		model.AddAttr(attrs, "device.type", info.Device)
		model.AddAttr(attrs, "user_agent.device.name", info.Device)
	}
	if info.DeviceModel != "" {
		model.AddAttr(attrs, "device.model.name", info.DeviceModel)
	}

	// Bot classification flag (boolean true/false)
	model.AddBoolAttr(attrs, "user_agent.is_bot", info.IsBot)
}
