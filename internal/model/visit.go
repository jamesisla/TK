package model

import "time"

type Visit struct {
	ID             string    `json:"id"`
	VisitorID      string    `json:"visitorId"`
	SessionID      string    `json:"sessionId"`
	IP             string    `json:"ip"`
	Path           string    `json:"path"`
	PageTitle      string    `json:"pageTitle"`
	Referrer       string    `json:"referrer"`
	ReferrerDomain string    `json:"referrerDomain"`
	DeviceType     string    `json:"deviceType"` // desktop, mobile, tablet
	Browser        string    `json:"browser"`
	OS             string    `json:"os"`
	City           string    `json:"city"`
	Country        string    `json:"country"`
	DurationSec    int       `json:"durationSec"`
	CreatedAt      time.Time `json:"createdAt"`
}

type TrackVisitRequest struct {
	VisitorID   string `json:"visitorId"`
	SessionID   string `json:"sessionId"`
	Path        string `json:"path"`
	PageTitle   string `json:"pageTitle"`
	Referrer    string `json:"referrer"`
	DeviceType  string `json:"deviceType"`
	Browser     string `json:"browser"`
	OS          string `json:"os"`
	DurationSec int    `json:"durationSec"`
}

type KeyCount struct {
	Name       string  `json:"name"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

type CategoryOfferDemand struct {
	Category string `json:"category"`
	Offered  int    `json:"offered"` // Artículos publicados
	Sought   int    `json:"sought"`  // Veces buscada a cambio
}

type DailyVisits struct {
	Date   string `json:"date"`
	Visits int    `json:"visits"`
	Users  int    `json:"users"`
}

type AnalyticsSummary struct {
	TotalVisits       int                   `json:"totalVisits"`
	UniqueVisitors    int                   `json:"uniqueVisitors"`
	LiveVisitors      int                   `json:"liveVisitors"`
	BounceRate        float64               `json:"bounceRate"`
	AvgDurationSec    int                   `json:"avgDurationSec"`
	TopPages          []KeyCount            `json:"topPages"`
	TopReferrers      []KeyCount            `json:"topReferrers"`
	DeviceBreakdown   []KeyCount            `json:"deviceBreakdown"`
	BrowserBreakdown  []KeyCount            `json:"browserBreakdown"`
	OSBreakdown       []KeyCount            `json:"osBreakdown"`
	CityBreakdown     []KeyCount            `json:"cityBreakdown"`
	DailyTimeline     []DailyVisits         `json:"dailyTimeline"`
	BarterTrends      []CategoryOfferDemand `json:"barterTrends"`
	TradeSuccessRate  float64               `json:"tradeSuccessRate"`
	TotalTradesDone   int                   `json:"totalTradesDone"`
	PendingTrades     int                   `json:"pendingTrades"`
}
