package links_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

type allowAll struct{}

func (allowAll) Blocked(ctx context.Context, host string) (bool, error) { return false, nil }

func newService(t *testing.T) (*links.Service, *links.Cache, *sqlcgen.Queries) {
	t.Helper()
	_, q := dbtest.Setup(t)
	cache := links.NewCache(16, time.Minute)
	return links.NewService(q, cache, allowAll{}), cache, q
}

func createUser(t *testing.T, q *sqlcgen.Queries, email string) sqlcgen.User {
	t.Helper()
	user, err := q.CreateUser(context.Background(), sqlcgen.CreateUserParams{Email: email, PasswordHash: "x"})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	return user
}

func TestCreateRejectsReservedSlug(t *testing.T) {
	svc, _, q := newService(t)
	user := createUser(t, q, "reserved@shortie.test")

	_, err := svc.Create(context.Background(), user.ID, links.CreateInput{
		Destination: "https://example.test",
		CustomSlug:  "login",
	})
	if !errors.Is(err, links.ErrReservedSlug) {
		t.Fatalf("error = %v, want ErrReservedSlug", err)
	}
}

func TestCreateRejectsNonHTTPAndOversized(t *testing.T) {
	svc, _, q := newService(t)
	user := createUser(t, q, "invalid@shortie.test")

	cases := map[string]string{
		"javascript scheme": "javascript:alert(1)",
		"no host":           "https://",
		"too long":          "https://example.test/" + strings.Repeat("a", 8192),
	}
	for name, destination := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), user.ID, links.CreateInput{Destination: destination})
			if !errors.Is(err, links.ErrInvalidURL) {
				t.Fatalf("error = %v, want ErrInvalidURL", err)
			}
		})
	}
}

func TestCreateRetriesRandomSlugCollision(t *testing.T) {
	svc, _, q := newService(t)
	user := createUser(t, q, "collision@shortie.test")

	if _, err := svc.Create(context.Background(), user.ID, links.CreateInput{
		Destination: "https://example.test/first",
		CustomSlug:  "dupdup1",
	}); err != nil {
		t.Fatalf("seed Create() error = %v", err)
	}

	generated := []string{"dupdup1", "uniq123"}
	svc.SlugGenerator = func() (string, error) {
		next := generated[0]
		generated = generated[1:]
		return next, nil
	}

	link, err := svc.Create(context.Background(), user.ID, links.CreateInput{Destination: "https://example.test/second"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if link.Slug != "uniq123" {
		t.Fatalf("slug = %q, want uniq123 after retry", link.Slug)
	}
}

func TestDisableEvictsCacheImmediately(t *testing.T) {
	svc, cache, q := newService(t)
	user := createUser(t, q, "evict@shortie.test")

	if _, err := svc.Create(context.Background(), user.ID, links.CreateInput{
		Destination: "https://example.test/promo",
		CustomSlug:  "promo",
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	cache.Set("promo", links.Link{ID: 1, Slug: "promo", Destination: "https://example.test/promo"})

	if err := svc.Disable(context.Background(), "promo"); err != nil {
		t.Fatalf("Disable() error = %v", err)
	}
	if _, ok := cache.Get("promo"); ok {
		t.Fatal("cache still serves a disabled link")
	}
}

func TestPatchOtherUsersLinkReturns404(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	authSvc := auth.NewService(q, time.Now)
	_, ownerToken, err := authSvc.Signup(ctx, "owner2@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup(owner) error = %v", err)
	}
	_, intruderToken, err := authSvc.Signup(ctx, "intruder@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup(intruder) error = %v", err)
	}
	owner, err := authSvc.UserFromToken(ctx, ownerToken)
	if err != nil {
		t.Fatalf("UserFromToken(owner) error = %v", err)
	}

	svc := links.NewService(q, links.NewCache(16, time.Minute), allowAll{})
	link, err := svc.Create(ctx, owner.ID, links.CreateInput{Destination: "https://example.test/owner"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	handler := httpx.RequireUser(authSvc)(links.NewHandler(svc, "https://shorte.id"))
	body, _ := json.Marshal(map[string]string{"destination": "https://evil.test"})
	path := "/api/links/" + strconv.FormatInt(link.ID, 10)

	asIntruder := httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(body))
	asIntruder.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: intruderToken})
	intruderRec := httptest.NewRecorder()
	handler.ServeHTTP(intruderRec, asIntruder)
	if intruderRec.Code != http.StatusNotFound {
		t.Fatalf("intruder status = %d, want 404", intruderRec.Code)
	}

	asOwner := httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(body))
	asOwner.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: ownerToken})
	ownerRec := httptest.NewRecorder()
	handler.ServeHTTP(ownerRec, asOwner)
	if ownerRec.Code != http.StatusOK {
		t.Fatalf("owner status = %d, want 200: %s", ownerRec.Code, ownerRec.Body)
	}
}

func TestCreateRejectsLongTitle(t *testing.T) {
	svc, _, q := newService(t)
	user := createUser(t, q, "longtitle@shortie.test")

	_, err := svc.Create(context.Background(), user.ID, links.CreateInput{
		Destination: "https://example.test",
		Title:       strings.Repeat("a", 201),
	})
	if !errors.Is(err, links.ErrTitleTooLong) {
		t.Fatalf("Create() error = %v, want ErrTitleTooLong", err)
	}
}

func TestUpdateRejectsLongTitle(t *testing.T) {
	svc, _, q := newService(t)
	user := createUser(t, q, "longtitle-update@shortie.test")

	long := strings.Repeat("a", 201)
	_, err := svc.Update(context.Background(), user.ID, 1, links.UpdateInput{Title: &long})
	if !errors.Is(err, links.ErrTitleTooLong) {
		t.Fatalf("Update() error = %v, want ErrTitleTooLong", err)
	}
}

// Slugs created before the alphabet lost its uppercase characters are still
// stored mixed case. The redirect handler lowercases the path, so the lookup
// has to meet it halfway.
func TestLookupFindsLegacyMixedCaseSlug(t *testing.T) {
	_, q := dbtest.Setup(t)
	user := createUser(t, q, "mixed-case@shortie.test")
	ctx := context.Background()

	if _, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      user.ID,
		Slug:        "QTSHxCF",
		Destination: "https://example.test/mixed",
	}); err != nil {
		t.Fatalf("InsertLink() error = %v", err)
	}

	got, err := links.NewDBStore(q).Lookup(ctx, "qtshxcf")
	if err != nil {
		t.Fatalf("Lookup() error = %v", err)
	}
	if got.Slug != "QTSHxCF" {
		t.Fatalf("Lookup().Slug = %q, want QTSHxCF", got.Slug)
	}
}

func TestGetReturnsOwnLinkOnly(t *testing.T) {
	svc, _, q := newService(t)
	owner := createUser(t, q, "get-owner@shortie.test")
	intruder := createUser(t, q, "get-intruder@shortie.test")
	ctx := context.Background()

	created, err := svc.Create(ctx, owner.ID, links.CreateInput{Destination: "https://example.test/get"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := svc.Get(ctx, owner.ID, created.ID)
	if err != nil {
		t.Fatalf("Get(owner) error = %v", err)
	}
	if got.Slug != created.Slug {
		t.Fatalf("Get(owner).Slug = %q, want %q", got.Slug, created.Slug)
	}

	if _, err := svc.Get(ctx, intruder.ID, created.ID); !errors.Is(err, links.ErrNotFound) {
		t.Fatalf("Get(intruder) error = %v, want ErrNotFound", err)
	}

	if _, err := svc.Get(ctx, owner.ID, created.ID+9999); !errors.Is(err, links.ErrNotFound) {
		t.Fatalf("Get(missing) error = %v, want ErrNotFound", err)
	}
}

func TestGetLinkHandlerStatuses(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	authSvc := auth.NewService(q, time.Now)
	_, ownerToken, err := authSvc.Signup(ctx, "get-handler-owner@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup(owner) error = %v", err)
	}
	_, intruderToken, err := authSvc.Signup(ctx, "get-handler-intruder@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup(intruder) error = %v", err)
	}
	owner, err := authSvc.UserFromToken(ctx, ownerToken)
	if err != nil {
		t.Fatalf("UserFromToken(owner) error = %v", err)
	}

	svc := links.NewService(q, links.NewCache(16, time.Minute), allowAll{})
	link, err := svc.Create(ctx, owner.ID, links.CreateInput{Destination: "https://example.test/handler"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	handler := httpx.RequireUser(authSvc)(links.NewHandler(svc, "https://shorte.id"))
	path := "/api/links/" + strconv.FormatInt(link.ID, 10)

	anon := httptest.NewRequest(http.MethodGet, path, nil)
	anonRec := httptest.NewRecorder()
	handler.ServeHTTP(anonRec, anon)
	if anonRec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", anonRec.Code)
	}

	badID := httptest.NewRequest(http.MethodGet, "/api/links/abc", nil)
	badID.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: ownerToken})
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badID)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad id status = %d, want 400", badRec.Code)
	}

	asIntruder := httptest.NewRequest(http.MethodGet, path, nil)
	asIntruder.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: intruderToken})
	intruderRec := httptest.NewRecorder()
	handler.ServeHTTP(intruderRec, asIntruder)
	if intruderRec.Code != http.StatusNotFound {
		t.Fatalf("intruder status = %d, want 404", intruderRec.Code)
	}

	asOwner := httptest.NewRequest(http.MethodGet, path, nil)
	asOwner.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: ownerToken})
	ownerRec := httptest.NewRecorder()
	handler.ServeHTTP(ownerRec, asOwner)
	if ownerRec.Code != http.StatusOK {
		t.Fatalf("owner status = %d, want 200: %s", ownerRec.Code, ownerRec.Body)
	}
	var body struct {
		Link struct {
			Slug string `json:"slug"`
		} `json:"link"`
	}
	if err := json.Unmarshal(ownerRec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Link.Slug != link.Slug {
		t.Fatalf("body slug = %q, want %q", body.Link.Slug, link.Slug)
	}
}
