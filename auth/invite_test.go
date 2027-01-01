package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/pg"
)

func TestGuestInvite(t *testing.T) {
	db := setup(t).db
	if err := db.Exec("CREATE TABLE guests (id uuid PRIMARY KEY, expires timestamptz, enrolled boolean DEFAULT false)").Error; err != nil {
		t.Fatal(err)
	}
	const pending = "id = ? AND NOT enrolled AND expires > now()"
	cfg := config()
	cfg.Hosts = cfg.Hosts[:1]
	cfg.Hosts[0].Owners = Owners{[]string{"owner@example.com"}}
	cfg.Hosts[0].Guests = &GuestAccess{
		Next: "/share",
		Pending: func(db *gorm.DB, id pg.ID) (bool, error) {
			res := db.Exec("SELECT 1 FROM guests WHERE "+pending, id)
			return res.RowsAffected == 1, res.Error
		},
		Activate: func(tx *gorm.DB, id pg.ID) (bool, error) {
			res := tx.Exec("UPDATE guests SET enrolled = true WHERE "+pending, id)
			return res.RowsAffected == 1, res.Error
		},
		Allow: func(db *gorm.DB, id pg.ID) (bool, error) {
			res := db.Exec("SELECT 1 FROM guests WHERE id = ? AND enrolled FOR SHARE", id)
			return res.RowsAffected == 1, res.Error
		},
	}
	cfg.Hosts[0].Google = buyerConfig().Hosts[0].Google
	if _, err := New(db, nil, cfg); err == nil {
		t.Fatal("Guests accepted Host.Google")
	}
	cfg.Hosts[0].Google = nil
	a, err := New(db, nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	gate := a.Private()
	gate.Exempt("GET /share", a.Require(Anyone, http.HandlerFunc(leak)))
	g := rig{t: t, a: a, srv: httptest.NewServer(gate.Wrap(http.HandlerFunc(leak)))}
	defer g.srv.Close()
	owner, err := createUser(db, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", apex+"/invite", nil)
	r.AddCookie(signedIn(t, a, apex, owner.ID))
	record := func(tx *gorm.DB, id pg.ID, expires time.Time) error {
		return tx.Exec("INSERT INTO guests (id, expires) VALUES (?, ?)", id, expires).Error
	}
	for _, withdraw := range []bool{true, false} {
		inv, err := a.InviteGuest(r, record)
		if err != nil {
			t.Fatal(err)
		}
		raw, ok := strings.CutPrefix(inv.URL, invitePath+"#")
		if !ok || follow(t, a, raw) != stale {
			t.Fatal("expected an invitation unusable as a sign-in link")
		}
		post := func(step string, credential []byte, cookie string) reply {
			body, _ := json.Marshal(map[string]any{"token": raw, "credential": json.RawMessage(credential)})
			return g.raw(apexHost, "POST", invitePath+"/"+step, "application/json", body, hdr{"Cookie": cookie})
		}
		begin := post("begin", nil, "")
		if begin.status != 200 || renewed(&http.Response{Header: begin.header}) != nil {
			t.Fatalf("begin: %d, want options without sign-in", begin.status)
		}
		key := newKey(apexHost)
		answer := key.create(t, begin.body, apex)
		k, err := http.ParseSetCookie(begin.header.Get("Set-Cookie"))
		if err != nil || k.Name != ceremonyCookie {
			t.Fatal("begin did not set a ceremony cookie")
		}
		cookie := ceremonyCookie + "=" + k.Value
		revoke := func() {
			if err := db.Exec("DELETE FROM guests WHERE id = ?", inv.UserID).Error; err != nil {
				t.Fatal(err)
			}
		}
		if withdraw {
			revoke()
		}
		finish := post("finish", answer, cookie)
		s := renewed(&http.Response{Header: finish.header})
		if withdraw {
			if s != nil || finish.status != 410 || post("begin", nil, "").status != 410 {
				t.Fatal("withdrew the invitation but could still register")
			}
			continue
		}
		if finish.status != 204 || s == nil || post("finish", answer, cookie).status != 410 {
			t.Fatalf("finish: %d, want exactly one sign-in", finish.status)
		}
		if g.page(apexHost, "/share", s.Value).status != 200 || g.page(apexHost, "/", s.Value).status != 403 {
			t.Fatal("guest should reach only the shared route")
		}
		guest := httptest.NewRequest("POST", apex+"/invite", nil)
		guest.AddCookie(s)
		if _, err := a.InviteGuest(guest, record); !errors.Is(err, ErrInviteRefused) {
			t.Fatalf("guest inviting another guest: %v", err)
		}
		if g.browserLogin(key, apex).status != 204 {
			t.Fatal("guest could not sign in with the new passkey")
		}
		revoke()
		if g.page(apexHost, "/share", s.Value).status != 403 || g.browserLogin(key, apex).status != 401 {
			t.Fatal("revocation left session or passkey access")
		}
	}
}
