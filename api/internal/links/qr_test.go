package links_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
	"github.com/vergiLgood1/shortie/api/internal/httpx"
	"github.com/vergiLgood1/shortie/api/internal/links"
)

type qrFixture struct {
	handler  http.Handler
	owner    string
	stranger string
	linkID   int64
}

// newQRFix seeds one owner with one link plus a second user who owns nothing.
func newQRFix(t *testing.T, slug string) qrFixture {
	t.Helper()
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	authSvc := auth.NewService(q, time.Now)
	_, ownerToken, err := authSvc.Signup(ctx, "qr-owner@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup(owner) error = %v", err)
	}
	_, strangerToken, err := authSvc.Signup(ctx, "qr-stranger@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup(stranger) error = %v", err)
	}
	owner, err := authSvc.UserFromToken(ctx, ownerToken)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}

	link, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      owner.ID,
		Slug:        slug,
		Destination: "https://example.test/qr",
	})
	if err != nil {
		t.Fatalf("InsertLink() error = %v", err)
	}

	svc := links.NewService(q, links.NewCache(16, time.Minute), allowAll{})
	return qrFixture{
		handler:  httpx.RequireUser(authSvc)(links.NewHandler(svc, "https://shorte.id")),
		owner:    ownerToken,
		stranger: strangerToken,
		linkID:   link.ID,
	}
}

func (f qrFixture) path() string {
	return "/api/links/" + strconv.FormatInt(f.linkID, 10) + "/qr.svg"
}

func (f qrFixture) get(t *testing.T, token, query string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, f.path()+query, nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func TestQRPayloadKeepsSlugCase(t *testing.T) {
	got := links.QRPayload("https://shorte.id/", "QTSHxCF")
	if got != "https://shorte.id/QTSHxCF" {
		t.Fatalf("payload = %q", got)
	}
}

func TestQRHandlerServesOwnerSVG(t *testing.T) {
	f := newQRFix(t, "qr-owner")

	rec := f.get(t, f.owner, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "image/svg+xml") {
		t.Fatalf("content-type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, max-age=86400" {
		t.Fatalf("cache-control = %q", got)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<svg") || !strings.Contains(body, "<rect") {
		t.Fatalf("body is not an SVG module grid: %.120q", body)
	}
}

func TestQRHandlerHidesOtherUsersLink(t *testing.T) {
	f := newQRFix(t, "qr-hidden")

	rec := f.get(t, f.stranger, "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404: %s", rec.Code, rec.Body)
	}
}

func TestQRHandlerRequiresSession(t *testing.T) {
	f := newQRFix(t, "qr-anon")

	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, f.path(), nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestQRScaleFallsBack(t *testing.T) {
	f := newQRFix(t, "qr-scale")

	for _, query := range []string{"", "?scale=999", "?scale=0", "?scale=abc"} {
		rec := f.get(t, f.owner, query)
		if rec.Code != http.StatusOK {
			t.Fatalf("%q status = %d, want 200", query, rec.Code)
		}
	}
}

func TestQRScaleChangesTheSize(t *testing.T) {
	f := newQRFix(t, "qr-size")

	small := f.get(t, f.owner, "?scale=2").Body.String()
	large := f.get(t, f.owner, "?scale=8").Body.String()

	if len(large) <= len(small) {
		t.Fatalf("scale 8 body (%d bytes) is not larger than scale 2 (%d bytes)", len(large), len(small))
	}
}

// A quiet zone means the four outermost modules on every side are light, so no
// dark run may start at the origin. An inverted render (light modules painted
// black) would fill the corner and still look like a plausible SVG.
func TestQRSVGHonoursTheQuietZone(t *testing.T) {
	f := newQRFix(t, "qr-quiet")

	body := f.get(t, f.owner, "").Body.String()

	if strings.Contains(body, "M0 0h") {
		t.Fatal("the dark path starts at the origin, so the code is inverted")
	}
	if !strings.Contains(body, "M24 24h") {
		t.Fatalf("expected the first dark module at the end of the quiet zone: %.400q", body)
	}
}
