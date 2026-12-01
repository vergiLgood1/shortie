package seed

import (
	"math"
	"math/rand"
	"time"
)

// linkSpec is one fixture row. Age is the distance between now and created_at.
type linkSpec struct {
	slug         string
	destination  string
	title        string
	age          time.Duration
	human        int
	bots         int
	mobileShare  float64
	disabled     bool
	reportReason string
}

type blockedDomain struct {
	domain string
	reason *string
}

// blockedDomainFixture is global, not owned by the demo user. Insert-only.
func blockedDomainFixture() []blockedDomain {
	return []blockedDomain{
		{domain: "malware.example"},
		{domain: "phish.example", reason: stringPtr("phishing")},
	}
}

func fixture() []linkSpec {
	return []linkSpec{
		{slug: "demo-launch", destination: "https://example.com/launch", title: "Product launch", age: 90 * day, human: 46, bots: 4, mobileShare: 0.80},
		{slug: "demo-newsletter", destination: "https://example.com/newsletter?utm_source=demo&utm_medium=email", title: "November newsletter", age: 75 * day, human: 31, bots: 3, mobileShare: 0.20},
		{slug: "demo-docs", destination: "https://example.com/docs", title: "Docs home", age: 60 * day, human: 18, bots: 1, mobileShare: 0.62, reportReason: "Impersonates a login page"},
		{slug: "demo-pricing", destination: "https://example.com/pricing", title: "Pricing", age: 45 * day, human: 9, mobileShare: 0.62},
		{slug: "demo-webinar", destination: "https://example.com/webinar", title: "Webinar signup", age: 21 * day, mobileShare: 0.62},
		{slug: "demo-old-campaign", destination: "https://example.com/old-campaign", title: "Old campaign", age: 60 * day, mobileShare: 0.62},
		{slug: "demo-dup-a", destination: "https://example.com/duplicate", title: "Duplicate A", age: 30 * day, human: 3, mobileShare: 0.62},
		{slug: "demo-dup-b", destination: "https://example.com/duplicate", title: "Duplicate B", age: 12 * day, human: 2, mobileShare: 0.62},
		{slug: "demo-disabled", destination: "https://example.com/archived", title: "Archived landing", age: 50 * day, human: 4, mobileShare: 0.62, disabled: true},
	}
}

const (
	day = 24 * time.Hour
	// maxClickAge keeps the fixture inside the 90-day analytics range.
	maxClickAge = 89
	decayDays   = 30.0
)

type click struct {
	At           time.Time
	ReferrerHost *string
	Country      *string
	DeviceClass  string
	IsBot        bool
}

var (
	countryWeights  = []float64{0.40, 0.20, 0.25, 0.15} // US, DE, ID, GB
	countries       = []string{"US", "DE", "ID", "GB"}
	referrerWeights = []float64{0.40, 0.20, 0.15, 0.25} // google, x, hn, direct
	referrers       = []string{"google.com", "x.com", "news.ycombinator.com", ""}
)

// clicksFor builds every click row for one link. The rng is shared across links
// so the whole fixture is one deterministic sequence.
func clicksFor(spec linkSpec, now time.Time, rng *rand.Rand) []click {
	out := make([]click, 0, spec.human+spec.bots)

	if spec.human > 0 {
		// One recent click guarantees the link is not "silent" in the 7-day
		// view; the rest keep the decayed spread.
		out = append(out, humanClick(now.Add(-time.Duration(2+rng.Intn(118))*time.Hour), spec, rng))
	}
	for i := 1; i < spec.human; i++ {
		out = append(out, humanClick(sampleAt(spec, now, rng), spec, rng))
	}
	for i := 0; i < spec.bots; i++ {
		out = append(out, click{
			At:           sampleAt(spec, now, rng),
			ReferrerHost: stringPtr("crawler"),
			DeviceClass:  "",
			IsBot:        true,
		})
	}
	return out
}

func humanClick(at time.Time, spec linkSpec, rng *rand.Rand) click {
	device := "desktop"
	if rng.Float64() < spec.mobileShare {
		device = "mobile"
	}
	country := countries[pickWeighted(rng, countryWeights)]
	referrer := referrers[pickWeighted(rng, referrerWeights)]
	var referrerPtr *string
	if referrer != "" {
		referrerPtr = &referrer
	}
	return click{
		At:           at,
		ReferrerHost: referrerPtr,
		Country:      &country,
		DeviceClass:  device,
	}
}

// sampleAt picks a day with a recent-days bias, then an hour inside it. A
// timestamp that would land in the future is pulled back to the last hours.
func sampleAt(spec linkSpec, now time.Time, rng *rand.Rand) time.Time {
	maxDays := int(spec.age.Hours()/24) - 1
	if maxDays > maxClickAge {
		maxDays = maxClickAge
	}
	if maxDays < 0 {
		maxDays = 0
	}

	weights := make([]float64, maxDays+1)
	var total float64
	for d := range weights {
		w := math.Exp(-float64(d) / decayDays)
		if day := now.AddDate(0, 0, -d).Weekday(); day == time.Saturday || day == time.Sunday {
			w *= 0.55
		}
		weights[d] = w
		total += w
	}

	draw := rng.Float64() * total
	daysAgo := maxDays
	for d, w := range weights {
		draw -= w
		if draw <= 0 {
			daysAgo = d
			break
		}
	}

	day := now.AddDate(0, 0, -daysAgo)
	at := time.Date(day.Year(), day.Month(), day.Day(), 8+rng.Intn(13), rng.Intn(60), 0, 0, time.UTC)
	if !at.Before(now) {
		at = now.Add(-time.Duration(5+rng.Intn(90)) * time.Minute)
	}
	return at
}

func pickWeighted(rng *rand.Rand, weights []float64) int {
	draw := rng.Float64()
	var sum float64
	for i, w := range weights {
		sum += w
		if draw < sum {
			return i
		}
	}
	return len(weights) - 1
}

func stringPtr(s string) *string { return &s }
