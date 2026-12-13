package core

// Node is a single proxy endpoint parsed from a subscription.
type Node struct {
	Tag  string `json:"tag"`
	Name string `json:"name"`
	Type string `json:"type"`
	Host string `json:"host"`
	Port int    `json:"port"`
	// Raw is the original share link, kept so outbounds survive a restart.
	Raw string `json:"raw"`
	// Outbound holds the full sing-box outbound object. It is persisted so
	// nodes that came from JSON subscriptions survive a restart.
	Outbound map[string]any `json:"outbound,omitempty"`
	// Delay is the last measured latency in ms, -1 when unknown.
	// It is exposed to the UI but Store strips it before writing profiles.json,
	// since a measurement from a previous run is stale.
	Delay   int    `json:"delay"`
	Country string `json:"country,omitempty"`
}

// RouteRule is a routing rule converted from Clash syntax or entered manually.
type RouteRule struct {
	Kind     string `json:"kind"` // domain, domain_suffix, ip_cidr, geoip, process_name, final…
	Value    string `json:"value"`
	Target   string `json:"target"` // outbound tag, "direct", "block" or "proxy"
	Disabled bool   `json:"disabled,omitempty"`
}

// Profile is an imported subscription.
type Profile struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SubURL    string `json:"subUrl"`
	UpdatedAt int64  `json:"updatedAt"`
	Nodes     []Node `json:"nodes"`

	// Provider-reported limits, filled from subscription headers when present.
	Used           int64  `json:"used"`
	Total          int64  `json:"total"`
	Expire         int64  `json:"expire"`
	UpdateInterval int    `json:"updateInterval"`
	WebPage        string `json:"webPage"`
	SupportURL     string `json:"supportUrl"`
	Description    string `json:"description,omitempty"`

	// Rules come from Clash/mihomo profiles; empty for plain link subscriptions.
	Rules []RouteRule `json:"rules,omitempty"`
	// AgeKey is kept so an age-encrypted subscription can refresh unattended.
	AgeKey string `json:"ageKey,omitempty"`
}

// Settings are persisted user preferences.
type Settings struct {
	ActiveProfile string      `json:"activeProfile"`
	ActiveNode    string      `json:"activeNode"`
	MixedPort     int         `json:"mixedPort"`
	ClashPort     int         `json:"clashPort"`
	ClashSecret   string      `json:"clashSecret"`
	SystemProxy   bool        `json:"systemProxy"`
	LaunchAtLogin bool        `json:"launchAtLogin"`
	PingMethod    string      `json:"pingMethod"`  // proxy_get, proxy_head, tcp, icmp
	PingDisplay   string      `json:"pingDisplay"` // dot, ms, both
	BetaChannel   bool        `json:"betaChannel"` // receive pre-release updates
	TunMode       bool        `json:"tunMode"`     // enable TUN (wintun) system-wide VPN
	KillSwitch    bool        `json:"killSwitch"`  // block traffic if the core dies unexpectedly
	DnsMode       string      `json:"dnsMode"`     // system, doh, dot, custom
	DnsServer     string      `json:"dnsServer"`   // upstream for doh/dot/custom
	FakeIP         bool        `json:"fakeIP"`         // use sing-box fakeip DNS server
	SplitDNS       bool        `json:"splitDNS"`       // resolve geosite-cn domains locally
	AutoConnect    bool        `json:"autoConnect"`    // connect automatically on app launch
	StartMinimized bool        `json:"startMinimized"` // start minimized to system tray
	AllowLAN       bool        `json:"allowLAN"`       // listen mixed inbound on 0.0.0.0
	TunMTU         int         `json:"tunMTU"`         // MTU for TUN interface (default 9000)
	LogLevel       string      `json:"logLevel"`       // sing-box log level: trace, debug, info, warn, error
	BypassLAN      bool        `json:"bypassLAN"`      // route private/LAN IPs directly
	BypassRU       bool        `json:"bypassRU"`       // route .ru domains and RU GeoIP directly
	CustomRules    []RouteRule `json:"customRules,omitempty"`
}

// State is the snapshot the UI renders.
type State struct {
	Running       bool   `json:"running"`
	Starting      bool   `json:"starting"`
	NetworkStatus string `json:"networkStatus"` // unknown, checking, online or offline for the active VPN node
	ActiveNode    string `json:"activeNode"`
	ActiveProfile string `json:"activeProfile"`
	StartedAt     int64  `json:"startedAt"`
	CoreVersion   string `json:"coreVersion"`
	MixedPort     int    `json:"mixedPort"`
	SystemProxy   bool   `json:"systemProxy"`
	LastError     string `json:"lastError"`
}

// Traffic is a single Clash API traffic sample, bytes per second.
type Traffic struct {
	Up   int64 `json:"up"`
	Down int64 `json:"down"`
}

// LogEntry is a core log line forwarded to the UI.
type LogEntry struct {
	Level   string `json:"level"`
	Message string `json:"message"`
	Time    int64  `json:"time"`
}

func defaultSettings() Settings {
	return Settings{
		MixedPort:   2080,
		ClashPort:   9090,
		ClashSecret: "kary-local",
		SystemProxy: true,
		DnsMode:     "system",
		TunMTU:      9000,
		LogLevel:    "warn",
		BypassLAN:   true,
	}
}
