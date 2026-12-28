package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/sweetrpg/entitlements-api/models"
)

const mePath = "/me/entitlements"

func decodeMe(t *testing.T, body []byte) MyEntitlementsVO {
	t.Helper()
	var out MyEntitlementsVO
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func find(list []MyEntitlementVO, key string) (MyEntitlementVO, bool) {
	for _, e := range list {
		if e.Key == key {
			return e, true
		}
	}
	return MyEntitlementVO{}, false
}

func TestMyEntitlementsRequireAVerifiedUserToken(t *testing.T) {
	r, _ := seedChecks(t)

	mustCode(t, do(r, "GET", mePath, "", ""), http.StatusUnauthorized)
	mustCode(t, do(r, "GET", mePath, "forged-token", ""), http.StatusUnauthorized)
	mustCode(t, do(r, "GET", mePath, userTok, ""), http.StatusOK)
}

func TestMyEntitlementsListEveryKeyWithTheEffectiveValue(t *testing.T) {
	r, st := seedChecks(t)
	st.AddGrant(models.Grant{UserID: "canonical-" + userTok, Key: "initiative.theme_slots", Value: 12, Status: models.GrantActive})

	rec := do(r, "GET", mePath, userTok, "")

	mustCode(t, rec, http.StatusOK)
	out := decodeMe(t, rec.Body.Bytes())
	if len(out.Entitlements) != 2 {
		t.Fatalf("listed %d, want 2: %s", len(out.Entitlements), rec.Body)
	}
	if slots, _ := find(out.Entitlements, "initiative.theme_slots"); slots.Value != float64(17) || slots.Type != models.TypeLimit {
		t.Errorf("theme_slots = %+v, want limit 17", slots)
	}
	if deluxe, _ := find(out.Entitlements, "initiative.deluxe"); deluxe.Value != false || deluxe.Type != models.TypeFlag {
		t.Errorf("deluxe = %+v, want flag false", deluxe)
	}
}

func TestMyEntitlementsShowAnOverrideWithoutNamingIt(t *testing.T) {
	r, _ := seedChecks(t)
	const reason = "support ticket 7 secret reason"
	mustCode(t, do(r, "PUT", "/admin/users/canonical-"+userTok+"/overrides/initiative.theme_slots", adminTok,
		`{"value":9,"reason":"`+reason+`"}`), http.StatusOK)

	rec := do(r, "GET", mePath, userTok, "")

	mustCode(t, rec, http.StatusOK)
	if slots, _ := find(decodeMe(t, rec.Body.Bytes()).Entitlements, "initiative.theme_slots"); slots.Value != float64(9) {
		t.Errorf("theme_slots = %+v, want the overridden 9", slots)
	}
	for _, leaked := range []string{reason, "override", "reason", "source", "audit"} {
		if strings.Contains(rec.Body.String(), leaked) {
			t.Errorf("response names %q: %s", leaked, rec.Body)
		}
	}
}

func TestMyEntitlementsClampLimitsToTheKeyMaximum(t *testing.T) {
	r, _ := newRouter(t)
	mustCode(t, do(r, "POST", "/admin/keys", adminTok, `{"key":"capped.slots","type":"limit","max":8}`), http.StatusCreated)
	mustCode(t, do(r, "PUT", "/admin/users/canonical-"+userTok+"/overrides/capped.slots", adminTok, `{"value":99,"reason":"r"}`), http.StatusOK)

	rec := do(r, "GET", mePath, userTok, "")

	mustCode(t, rec, http.StatusOK)
	if capped, _ := find(decodeMe(t, rec.Body.Bytes()).Entitlements, "capped.slots"); capped.Value != float64(8) {
		t.Errorf("capped.slots = %+v, want clamped to 8", capped)
	}
}

func TestMyEntitlementsCarryOnlyPublicFields(t *testing.T) {
	r, _ := newRouter(t)
	mustCode(t, do(r, "POST", "/admin/keys", adminTok, `{"key":"a.b","type":"limit","description":"A limit","ttl_seconds":30,"max":5}`), http.StatusCreated)

	rec := do(r, "GET", mePath, userTok, "")

	mustCode(t, rec, http.StatusOK)
	var raw struct {
		Entitlements []map[string]any `json:"entitlements"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil || len(raw.Entitlements) != 1 {
		t.Fatalf("body = %s, err = %v", rec.Body, err)
	}
	allowed := map[string]bool{"key": true, "type": true, "value": true, "name": true, "description": true}
	for field := range raw.Entitlements[0] {
		if !allowed[field] {
			t.Errorf("item carries %q, want only key, type, value, name, description", field)
		}
	}
	if raw.Entitlements[0]["description"] != "A limit" {
		t.Errorf("description = %v, want A limit", raw.Entitlements[0]["description"])
	}
}

func TestMyEntitlementsIgnoreAUserIDInTheRequest(t *testing.T) {
	r, st := seedChecks(t)
	st.AddGrant(models.Grant{UserID: "someone-else", Key: "initiative.theme_slots", Value: 99, Status: models.GrantActive})

	rec := do(r, "GET", mePath+"?user_id=someone-else&userId=someone-else", userTok, "")

	mustCode(t, rec, http.StatusOK)
	if slots, _ := find(decodeMe(t, rec.Body.Bytes()).Entitlements, "initiative.theme_slots"); slots.Value != float64(5) {
		t.Errorf("theme_slots = %+v, want the caller's own 5", slots)
	}
}

func TestMyEntitlementsAreNotSharedAcrossUsers(t *testing.T) {
	r, _ := seedChecks(t)

	rec := do(r, "GET", mePath, userTok, "")

	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "private") {
		t.Errorf("Cache-Control = %q, want private", cc)
	}
}
