package catalog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sweetrpg/common.go/logging"
	"github.com/sweetrpg/entitlements-api/constants"
	"github.com/sweetrpg/entitlements-api/data"
	"github.com/sweetrpg/entitlements-api/models"
	"github.com/zerodha/logf"
)

var ctx = context.Background()

func newSvc(t *testing.T) (*Service, *data.MemoryStore) {
	t.Helper()
	st := data.NewMemoryStore()
	return New(st), st
}

// seed registers a limit and a flag key, a free default tier, and a plus tier.
func seed(t *testing.T, s *Service) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := s.CreateKey(ctx, "admin", KeyInput{Key: "initiative.theme_slots", Type: models.TypeLimit, TTLSeconds: 60})
	must(err)
	_, err = s.CreateKey(ctx, "admin", KeyInput{Key: "initiative.deluxe", Type: models.TypeFlag})
	must(err)
	_, err = s.CreateTier(ctx, "admin", TierInput{Slug: "free", Name: "Free", Values: map[string]any{"initiative.theme_slots": 5.0, "initiative.deluxe": false}})
	must(err)
	_, err = s.CreateTier(ctx, "admin", TierInput{Slug: "plus", Name: "Plus", Values: map[string]any{"initiative.theme_slots": 20.0, "initiative.deluxe": true}})
	must(err)
	must(s.SetDefaultTier(ctx, "admin", "free"))
}

func value(t *testing.T, s *Service, user, key string) int64 {
	t.Helper()
	r, err := s.Check(ctx, user, []string{key})
	if err != nil {
		t.Fatal(err)
	}
	return r[0].Value
}

func TestCreateKeyRejectsDuplicate(t *testing.T) {
	s, _ := newSvc(t)
	in := KeyInput{Key: "a.b", Type: models.TypeFlag}
	if _, err := s.CreateKey(ctx, "admin", in); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateKey(ctx, "admin", in); !errors.Is(err, ErrDuplicate) {
		t.Errorf("err = %v, want duplicate", err)
	}
}

func TestCreateKeyValidation(t *testing.T) {
	s, _ := newSvc(t)
	bad := []KeyInput{
		{Key: "nodots", Type: models.TypeFlag},
		{Key: "a.b", Type: "weird"},
		{Key: "a.b", Type: models.TypeFlag, TTLSeconds: -1},
		{Key: "a.b", Type: models.TypeFlag, TTLSeconds: 999999},
	}
	for _, in := range bad {
		if _, err := s.CreateKey(ctx, "admin", in); !errors.Is(err, models.ErrInvalid) {
			t.Errorf("%+v err = %v", in, err)
		}
	}
}

func TestDeletedKeyCanBeRecreated(t *testing.T) {
	s, _ := newSvc(t)
	in := KeyInput{Key: "a.b", Type: models.TypeFlag}
	_, _ = s.CreateKey(ctx, "admin", in)
	if err := s.DeleteKey(ctx, "admin", "a.b"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateKey(ctx, "admin", in); err != nil {
		t.Errorf("recreate: %v", err)
	}
	if err := s.DeleteKey(ctx, "admin", "missing.key"); !errors.Is(err, ErrNotFound) {
		t.Errorf("delete missing = %v", err)
	}
}

func TestUpdateKey(t *testing.T) {
	s, _ := newSvc(t)
	seed(t, s)
	k, err := s.UpdateKey(ctx, "admin2", "initiative.deluxe", "new desc", 30, nil)
	if err != nil || k.Description != "new desc" || k.TTLSeconds != 30 || k.UpdatedBy != "admin2" || k.CreatedBy != "admin" {
		t.Errorf("k = %+v err = %v", k, err)
	}
	if _, err := s.UpdateKey(ctx, "admin", "nope.nope", "", 0, nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing = %v", err)
	}
	if _, err := s.UpdateKey(ctx, "admin", "initiative.deluxe", "", -5, nil); !errors.Is(err, models.ErrInvalid) {
		t.Errorf("bad ttl = %v", err)
	}
}

func TestTierValidation(t *testing.T) {
	s, _ := newSvc(t)
	seed(t, s)
	bad := []TierInput{
		{Slug: "Bad Slug", Name: "x"},
		{Slug: "x", Name: " "},
		{Slug: "x", Name: "x", Values: map[string]any{"unknown.key": 1.0}},
		{Slug: "x", Name: "x", Values: map[string]any{"initiative.theme_slots": true}},
		{Slug: "x", Name: "x", Values: map[string]any{"initiative.deluxe": 3.0}},
	}
	for _, in := range bad {
		if _, err := s.CreateTier(ctx, "admin", in); !errors.Is(err, models.ErrInvalid) {
			t.Errorf("%+v err = %v", in, err)
		}
	}
	if _, err := s.CreateTier(ctx, "admin", TierInput{Slug: "free", Name: "Dup"}); !errors.Is(err, ErrDuplicate) {
		t.Errorf("dup tier = %v", err)
	}
}

func TestUpdateAndDeleteTier(t *testing.T) {
	s, _ := newSvc(t)
	seed(t, s)
	got, err := s.UpdateTier(ctx, "admin", TierInput{Slug: "plus", Name: "Plus+", Values: map[string]any{"initiative.theme_slots": 50.0}})
	if err != nil || got.Name != "Plus+" || len(got.Values) != 1 {
		t.Errorf("got %+v err %v", got, err)
	}
	if _, err := s.UpdateTier(ctx, "admin", TierInput{Slug: "ghost", Name: "x"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("update missing = %v", err)
	}
	if err := s.DeleteTier(ctx, "admin", "free"); !errors.Is(err, ErrInUse) {
		t.Errorf("delete default = %v", err)
	}
	if err := s.DeleteTier(ctx, "admin", "plus"); err != nil {
		t.Errorf("delete plus = %v", err)
	}
	if err := s.DeleteTier(ctx, "admin", "plus"); !errors.Is(err, ErrNotFound) {
		t.Errorf("delete twice = %v", err)
	}
	tiers, _ := s.ListTiers(ctx, 10, 0)
	if len(tiers) != 1 || tiers[0].Slug != "free" {
		t.Errorf("tiers = %+v", tiers)
	}
}

func TestSetDefaultTierRequiresExistingTier(t *testing.T) {
	s, _ := newSvc(t)
	if err := s.SetDefaultTier(ctx, "admin", "ghost"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
	seed(t, s)
	_ = s.SetDefaultTier(ctx, "admin", "plus")
	if id, _ := s.DefaultTier(ctx); id != "plus" {
		t.Errorf("default = %q", id)
	}
}

func TestEveryWriteIsAudited(t *testing.T) {
	s, _ := newSvc(t)
	seed(t, s)
	_, _ = s.UpdateKey(ctx, "admin", "initiative.deluxe", "d", 0, nil)
	_ = s.DeleteKey(ctx, "admin", "initiative.deluxe")
	entries, _ := s.ListAudit(ctx, 100, 0)
	// 2 key creates + 2 tier creates + set_default + update + delete
	if len(entries) != 7 {
		t.Fatalf("entries = %d", len(entries))
	}
	if entries[0].Action != "delete" || entries[0].Actor != "admin" || entries[0].Subject != "initiative.deluxe" {
		t.Errorf("newest = %+v", entries[0])
	}
}

func TestNewUserGetsDefaultTier(t *testing.T) {
	s, _ := newSvc(t)
	seed(t, s)
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 5 {
		t.Errorf("value = %d, want 5", v)
	}
}

func TestRaisingDefaultLimitNeedsNoDeploy(t *testing.T) {
	s, _ := newSvc(t)
	seed(t, s)
	_, _ = s.UpdateTier(ctx, "admin", TierInput{Slug: "free", Name: "Free", Values: map[string]any{"initiative.theme_slots": 9.0}})
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 9 {
		t.Errorf("value = %d, want 9", v)
	}
}

func TestTierGrantsAreAlternativesAndKeyGrantsAdd(t *testing.T) {
	s, st := newSvc(t)
	seed(t, s)
	st.AddGrant(models.Grant{UserID: "u1", TierID: "plus", Status: models.GrantActive})
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 20 {
		t.Errorf("tier grant should beat the default: %d", v)
	}
	st.AddGrant(models.Grant{UserID: "u1", Key: "initiative.theme_slots", Value: 12, Status: models.GrantActive})
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 32 {
		t.Errorf("key grant should add to the tier value: %d", v)
	}
	st.AddGrant(models.Grant{UserID: "u1", Key: "initiative.theme_slots", Value: 40, Status: models.GrantActive})
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 72 {
		t.Errorf("key grants should sum: %d", v)
	}
	if v := value(t, s, "u1", "initiative.deluxe"); v != 1 {
		t.Errorf("flag from plus = %d", v)
	}
	if v := value(t, s, "other", "initiative.deluxe"); v != 0 {
		t.Errorf("other user flag = %d", v)
	}
}

func TestPurchasedUnitsAddToTierValueAndEndIndependently(t *testing.T) {
	s, st := newSvc(t)
	seed(t, s)
	_, _ = s.UpdateTier(ctx, "admin", TierInput{Slug: "free", Name: "Free", Values: map[string]any{"initiative.theme_slots": 1.0}})
	for _, id := range []string{"pi_1", "pi_2", "pi_3"} {
		st.AddGrant(models.Grant{UserID: "u1", Key: "initiative.theme_slots", Value: 1, Status: models.GrantActive, Source: models.SourceStripePurchase, ExternalID: id})
	}
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 4 {
		t.Fatalf("value = %d, want 4", v)
	}
	st.AddGrant(models.Grant{UserID: "u1", Key: "initiative.theme_slots", Value: 1, Status: models.GrantRevoked, Source: models.SourceStripePurchase, ExternalID: "pi_4"})
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 4 {
		t.Errorf("revoked unit counted: %d", v)
	}
}

func TestKeyLevelFlagGrantTurnsFlagOnOnce(t *testing.T) {
	s, st := newSvc(t)
	seed(t, s)
	if v := value(t, s, "u1", "initiative.deluxe"); v != 0 {
		t.Fatalf("flag before grant = %d", v)
	}
	st.AddGrant(models.Grant{UserID: "u1", Key: "initiative.deluxe", Status: models.GrantActive})
	st.AddGrant(models.Grant{UserID: "u1", Key: "initiative.deluxe", Value: 1, Status: models.GrantActive})
	if v := value(t, s, "u1", "initiative.deluxe"); v != 1 {
		t.Errorf("flag with two grants = %d, want 1", v)
	}
}

func TestExpiredKeyGrantDoesNotAdd(t *testing.T) {
	s, st := newSvc(t)
	seed(t, s)
	past := time.Now().Add(-time.Hour)
	st.AddGrant(models.Grant{UserID: "u1", Key: "initiative.theme_slots", Value: 7, Status: models.GrantActive, ValidUntil: &past})
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 5 {
		t.Errorf("value = %d, want the default 5", v)
	}
}

func TestExpiredAndEndedGrantsDoNotCount(t *testing.T) {
	s, st := newSvc(t)
	seed(t, s)
	past := time.Now().Add(-time.Hour)
	st.AddGrant(models.Grant{UserID: "u1", TierID: "plus", Status: models.GrantActive, ValidUntil: &past})
	st.AddGrant(models.Grant{UserID: "u1", TierID: "plus", Status: models.GrantEnded})
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 5 {
		t.Errorf("value = %d, want default 5", v)
	}
}

func TestGrantOfDeletedTierContributesNothing(t *testing.T) {
	s, st := newSvc(t)
	seed(t, s)
	st.AddGrant(models.Grant{UserID: "u1", TierID: "plus", Status: models.GrantActive})
	_ = s.DeleteTier(ctx, "admin", "plus")
	if v := value(t, s, "u1", "initiative.theme_slots"); v != 5 {
		t.Errorf("value = %d", v)
	}
}

func TestNoDefaultTierMeansZero(t *testing.T) {
	s, _ := newSvc(t)
	_, _ = s.CreateKey(ctx, "admin", KeyInput{Key: "a.b", Type: models.TypeLimit})
	if v := value(t, s, "u1", "a.b"); v != 0 {
		t.Errorf("value = %d", v)
	}
}

func TestUnknownKeyIsAnError(t *testing.T) {
	s, _ := newSvc(t)
	seed(t, s)
	_, err := s.Check(ctx, "u1", []string{"initiative.theme_slots", "initiative.theme_slotz"})
	var unknown UnknownKeysError
	if !errors.As(err, &unknown) || len(unknown.Keys) != 1 || unknown.Keys[0] != "initiative.theme_slotz" {
		t.Errorf("err = %v", err)
	}
}

func TestCheckReturnsTTLTypeAndDedupes(t *testing.T) {
	s, _ := newSvc(t)
	seed(t, s)
	r, err := s.Check(ctx, "u1", []string{"initiative.theme_slots", "initiative.theme_slots"})
	if err != nil || len(r) != 1 || r[0].TTLSeconds != 60 || r[0].Type != models.TypeLimit {
		t.Errorf("r = %+v err = %v", r, err)
	}
}

func TestCheckPrefix(t *testing.T) {
	s, _ := newSvc(t)
	seed(t, s)
	_, _ = s.CreateKey(ctx, "admin", KeyInput{Key: "other.thing", Type: models.TypeFlag})
	r, err := s.CheckPrefix(ctx, "u1", "initiative.")
	if err != nil || len(r) != 2 || r[0].Key != "initiative.deluxe" || r[1].Key != "initiative.theme_slots" {
		t.Errorf("r = %+v err = %v", r, err)
	}
}

type failingAudit struct{ *data.MemoryStore }

func (failingAudit) AppendAudit(context.Context, models.AuditEntry) error {
	return errors.New("db down")
}

func TestAuditFailureDoesNotFailTheWrite(t *testing.T) {
	logging.Init()
	s := New(failingAudit{data.NewMemoryStore()})
	if _, err := s.CreateKey(ctx, "admin", KeyInput{Key: "a.b", Type: models.TypeFlag}); err != nil {
		t.Errorf("err = %v", err)
	}
	if keys, _ := s.ListKeys(ctx, "", 10, 0); len(keys) != 1 {
		t.Errorf("keys = %d", len(keys))
	}
}

// noUniqueStore accepts a duplicate insert, the way MongoDB does when its unique index does not
// exist. The service must still reject duplicates on its own.
type noUniqueStore struct{ *data.MemoryStore }

func (n noUniqueStore) InsertKey(ctx context.Context, k *models.Key, actor string) error {
	if err := n.MemoryStore.InsertKey(ctx, k, actor); err != nil && !errors.Is(err, data.ErrDuplicate) {
		return err
	}
	return nil
}

func (n noUniqueStore) InsertTier(ctx context.Context, t *models.Tier, actor string) error {
	if err := n.MemoryStore.InsertTier(ctx, t, actor); err != nil && !errors.Is(err, data.ErrDuplicate) {
		return err
	}
	return nil
}

func (n noUniqueStore) InsertProduct(ctx context.Context, p *models.Product, actor string) error {
	if err := n.MemoryStore.InsertProduct(ctx, p, actor); err != nil && !errors.Is(err, data.ErrDuplicate) {
		return err
	}
	return nil
}

func TestDuplicatesAreRejectedWithoutADatabaseUniqueIndex(t *testing.T) {
	s := New(noUniqueStore{data.NewMemoryStore()})
	if _, err := s.CreateKey(ctx, "admin", KeyInput{Key: "a.b", Type: models.TypeFlag}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateKey(ctx, "admin", KeyInput{Key: "a.b", Type: models.TypeFlag}); !errors.Is(err, ErrDuplicate) {
		t.Errorf("duplicate key: err = %v", err)
	}
	tier := TierInput{Slug: "free", Name: "Free", Values: map[string]any{"a.b": true}}
	if _, err := s.CreateTier(ctx, "admin", tier); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTier(ctx, "admin", tier); !errors.Is(err, ErrDuplicate) {
		t.Errorf("duplicate tier: err = %v", err)
	}
	prod := ProductInput{Slug: "p", Name: "P", Billing: models.BillingOneOff, Entitlements: map[string]any{"a.b": true}}
	if _, err := s.CreateProduct(ctx, "admin", prod); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateProduct(ctx, "admin", prod); !errors.Is(err, ErrDuplicate) {
		t.Errorf("duplicate product: err = %v", err)
	}
	if list, _ := s.ListKeys(ctx, "", 50, 0); len(list) != 1 {
		t.Errorf("keys stored = %d, want 1", len(list))
	}
}

func TestCheckAllListsEveryKeyAcrossPages(t *testing.T) {
	s, _ := newSvc(t)
	total := constants.MaxBatchKeys + 5
	for i := 0; i < total; i++ {
		if _, err := s.CreateKey(ctx, "admin", KeyInput{Key: fmt.Sprintf("many.key_%03d", i), Type: models.TypeFlag}); err != nil {
			t.Fatal(err)
		}
	}

	results, err := s.CheckAll(ctx, "user-1")

	if err != nil {
		t.Fatal(err)
	}
	if len(results) != total {
		t.Errorf("listed %d keys, want %d", len(results), total)
	}
}

func TestCheckAllWithNoKeysIsEmpty(t *testing.T) {
	s, _ := newSvc(t)

	results, err := s.CheckAll(ctx, "user-1")

	if err != nil || len(results) != 0 {
		t.Errorf("results = %v, err = %v, want none", results, err)
	}
}

// logsOf swaps in a logger that writes to the returned buffer for the rest of the test.
func logsOf(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	prev := logging.Logger
	logging.Logger = logf.New(logf.Opts{Writer: buf, Level: logf.WarnLevel})
	t.Cleanup(func() { logging.Logger = prev })
	return buf
}

func TestCheckAllCutsAtTheCapAndWarns(t *testing.T) {
	s, _ := newSvc(t)
	for i := 0; i <= constants.MaxListedKeys; i++ {
		if _, err := s.CreateKey(ctx, "admin", KeyInput{Key: fmt.Sprintf("cap.key_%04d", i), Type: models.TypeFlag}); err != nil {
			t.Fatal(err)
		}
	}
	logs := logsOf(t)

	results, err := s.CheckAll(ctx, "user-1")

	if err != nil {
		t.Fatal(err)
	}
	if len(results) != constants.MaxListedKeys {
		t.Errorf("listed %d keys, want the cap %d", len(results), constants.MaxListedKeys)
	}
	if !strings.Contains(logs.String(), "truncated") {
		t.Errorf("no truncation warning logged: %q", logs.String())
	}
}

func TestCheckAllAtExactlyTheCapDoesNotWarn(t *testing.T) {
	s, _ := newSvc(t)
	for i := 0; i < constants.MaxListedKeys; i++ {
		if _, err := s.CreateKey(ctx, "admin", KeyInput{Key: fmt.Sprintf("cap.key_%04d", i), Type: models.TypeFlag}); err != nil {
			t.Fatal(err)
		}
	}
	logs := logsOf(t)

	results, err := s.CheckAll(ctx, "user-1")

	if err != nil || len(results) != constants.MaxListedKeys {
		t.Fatalf("results = %d, err = %v, want all %d", len(results), err, constants.MaxListedKeys)
	}
	if logs.Len() != 0 {
		t.Errorf("unexpected log output: %q", logs.String())
	}
}
