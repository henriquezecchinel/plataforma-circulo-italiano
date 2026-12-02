package services

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"circuloitaliano/internal/db"
	"circuloitaliano/internal/models"
	"golang.org/x/crypto/bcrypt"
)

var testContext = context.Background()

func fixture(t *testing.T) (*Service, models.User) {
	t.Helper()
	store, err := db.Open(filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	s := New(store)
	s.Now = func() time.Time { return time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC) }
	u, err := s.CreateUser(testContext, "responsavel", "Responsável", "somente-teste-12345")
	if err != nil {
		t.Fatal(err)
	}
	return s, u
}
func mustItem(t *testing.T, s *Service) models.Item {
	t.Helper()
	i, e := s.CreateItem(testContext, models.Item{Name: "Arroz", Category: "Alimentos", Unit: "kg"})
	if e != nil {
		t.Fatal(e)
	}
	return i
}
func movement(kind string, item int64, qty int64) MovementInput {
	return MovementInput{Type: kind, ItemID: item, Quantity: models.Milli(qty), Date: "2026-11-16", Purpose: map[bool]string{true: "Distribuição", false: ""}[kind == "exit"]}
}
func count(t *testing.T, s *Service, table string) int {
	t.Helper()
	var n int
	if err := s.Store.DB.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPasswordSaltSessionsExpiryRevocationAndPersistence(t *testing.T) {
	s, u := fixture(t)
	u2, err := s.CreateUser(testContext, "outro", "Outro responsável", "somente-teste-12345")
	if err != nil {
		t.Fatal(err)
	}
	var h1, h2 string
	if err = s.Store.DB.QueryRow("SELECT password_hash FROM users WHERE id=?", u.ID).Scan(&h1); err != nil {
		t.Fatal(err)
	}
	if err = s.Store.DB.QueryRow("SELECT password_hash FROM users WHERE id=?", u2.ID).Scan(&h2); err != nil {
		t.Fatal(err)
	}
	if h1 == h2 || h1 == "somente-teste-12345" {
		t.Fatal("passwords lack distinct salts")
	}
	if bcrypt.CompareHashAndPassword([]byte(h1), []byte("somente-teste-12345")) != nil {
		t.Fatal("invalid bcrypt hash")
	}
	for _, credentials := range [][2]string{{"responsavel", "wrong"}, {"nobody", "somente-teste-12345"}, {"' OR 1=1 --", "wrong"}} {
		if _, _, _, err = s.Login(testContext, credentials[0], credentials[1]); err == nil {
			t.Fatal("invalid login accepted")
		}
	}
	got, token, _, err := s.Login(testContext, "responsavel", "somente-teste-12345")
	if err != nil || got.ID != u.ID {
		t.Fatalf("login: %v", err)
	}
	var stored string
	if err = s.Store.DB.QueryRow("SELECT token_hash FROM sessions").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == token || len(stored) != 64 || len(token) != 43 {
		t.Fatal("session not safely stored")
	}
	path := s.Store.Path
	if err = s.Store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	s.Store = reopened
	if _, err = s.Authenticate(testContext, token); err != nil {
		t.Fatal("session did not survive restart", err)
	}
	if err = s.Logout(testContext, token); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Authenticate(testContext, token); err == nil {
		t.Fatal("logout did not revoke")
	}
	_, token, _, err = s.Login(testContext, "responsavel", "somente-teste-12345")
	if err != nil {
		t.Fatal(err)
	}
	start := s.Now()
	s.Now = func() time.Time { return start.Add(9 * time.Hour) }
	if _, err = s.Authenticate(testContext, token); err == nil {
		t.Fatal("expired cookie accepted")
	}
}

func TestMovementsAtomicFixedPointAndImmutable(t *testing.T) {
	s, u := fixture(t)
	item := mustItem(t, s)
	for i := 0; i < 10; i++ {
		m, err := s.CreateMovement(testContext, movement("entry", item.ID, 100), u)
		if err != nil {
			t.Fatal(err)
		}
		if m.Donor != "" || m.Quantity != 0.1 || m.ResponsibleName != u.Name {
			t.Fatalf("bad entry %+v", m)
		}
	}
	if _, err := s.CreateMovement(testContext, movement("exit", item.ID, 1001), u); err == nil {
		t.Fatal("excess withdrawal accepted")
	}
	if count(t, s, "movements") != 10 {
		t.Fatal("failed transaction inserted movement")
	}
	// A foreign-key failure occurs AFTER stock update; rollback must restore balance.
	if _, err := s.CreateMovement(testContext, movement("entry", item.ID, 500), models.User{ID: 999, Name: "not a user"}); err == nil {
		t.Fatal("expected foreign key failure")
	}
	items, err := s.Items(testContext, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if items[0].Balance != 1 {
		t.Fatalf("fixed point/rollback failed %+v", items)
	}
	m, err := s.CreateMovement(testContext, movement("exit", item.ID, 1000), u)
	if err != nil {
		t.Fatal(err)
	}
	if m.Quantity != 1 {
		t.Fatal(m)
	}
	items, err = s.Items(testContext, "", "")
	if err != nil || items[0].Balance != 0 {
		t.Fatalf("zero balance: %+v %v", items, err)
	}
	for _, q := range []string{"UPDATE movements SET quantity_milli=999 WHERE id=1", "DELETE FROM movements WHERE id=1"} {
		if _, err = s.Store.DB.Exec(q); err == nil {
			t.Fatal("ledger was mutable")
		}
	}
	if err = db.Integrity(s.Store.DB); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentWithdrawalsNeverNegative(t *testing.T) {
	s, u := fixture(t)
	i := mustItem(t, s)
	if _, err := s.CreateMovement(testContext, movement("entry", i.ID, 10000), u); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	out := make(chan error, 50)
	for n := 0; n < 50; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.CreateMovement(testContext, movement("exit", i.ID, 1000), u)
			out <- err
		}()
	}
	wg.Wait()
	close(out)
	ok, conflicts := 0, 0
	for err := range out {
		if err == nil {
			ok++
		} else {
			var e *Error
			if !errors.As(err, &e) || e.Status != 409 {
				t.Fatal("unexpected error", err)
			}
			conflicts++
		}
	}
	if ok != 10 || conflicts != 40 {
		t.Fatalf("success=%d conflicts=%d", ok, conflicts)
	}
	items, err := s.Items(testContext, "", "")
	if err != nil || items[0].Balance != 0 {
		t.Fatalf("negative or wrong balance %+v %v", items, err)
	}
	if count(t, s, "movements") != 11 {
		t.Fatal("ledger count wrong")
	}
}

func TestMovementValidationAndHistoryIndependentBalance(t *testing.T) {
	s, u := fixture(t)
	item := mustItem(t, s)
	for _, change := range []func(*MovementInput){func(m *MovementInput) { m.Quantity = 0 }, func(m *MovementInput) { m.Quantity = -1 }, func(m *MovementInput) { m.Date = "2026-02-30" }, func(m *MovementInput) { m.ItemID = 999 }, func(m *MovementInput) { m.Type = "other" }, func(m *MovementInput) { m.Type = "exit" }, func(m *MovementInput) { m.CampaignID = new(int64) }} {
		m := movement("entry", item.ID, 1000)
		change(&m)
		if _, err := s.CreateMovement(testContext, m, u); err == nil {
			t.Fatalf("invalid movement accepted %+v", m)
		}
	}
	entry := movement("entry", item.ID, 5000)
	entry.Date = "2026-11-01"
	entry.Donor = "Doador"
	if _, err := s.CreateMovement(testContext, entry, u); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateMovement(testContext, movement("exit", item.ID, 1000), u); err != nil {
		t.Fatal(err)
	}
	f := MovementFilter{From: "2026-11-15", To: "2026-11-16", Category: "Alimentos", ItemID: "1", Type: "exit", Page: 1, PageSize: 1}
	p, err := s.Movements(testContext, f)
	if err != nil || p.Total != 1 || len(p.Items) != 1 || p.Items[0].Type != "exit" {
		t.Fatalf("filter %+v %v", p, err)
	}
	f.Page = 2
	p, err = s.Movements(testContext, f)
	if err != nil || p.Total != 1 || len(p.Items) != 0 {
		t.Fatalf("pagination %+v %v", p, err)
	}
	items, err := s.Items(testContext, "Alimentos", "Arroz")
	if err != nil || len(items) != 1 || items[0].Balance != 4 {
		t.Fatalf("global stock changed with history %+v %v", items, err)
	}
	d, err := s.Dashboard(testContext)
	if err != nil || d.MovementsCount != 2 || d.ItemsInStock != 1 {
		t.Fatalf("dashboard %+v %v", d, err)
	}
	for _, f := range []MovementFilter{{Page: 0, PageSize: 20}, {Page: 1, PageSize: 101}, {Page: 1, PageSize: 20, ItemID: "abc"}, {Page: 1, PageSize: 20, From: "2026-11-30", To: "2026-11-01"}} {
		if _, err = s.Movements(testContext, f); err == nil {
			t.Fatalf("accepted filter %+v", f)
		}
	}
	for _, i := range []models.Item{{Name: "x", Category: "y"}, {Name: "", Category: "y", Unit: "kg"}} {
		if _, err = s.CreateItem(testContext, i); err == nil {
			t.Fatal("missing required item fields accepted")
		}
	}
	if _, err = s.CreateItem(testContext, item); err == nil {
		t.Fatal("duplicate item accepted")
	}
}

func TestVolunteerLifecycleDoesNotCreateLogin(t *testing.T) {
	s, _ := fixture(t)
	before := count(t, s, "users")
	v, err := s.SaveVolunteer(testContext, models.Volunteer{Name: "Voluntário", Contact: "contato@example.invalid", Availability: "Sábado"}, true)
	if err != nil || v.Status != "active" {
		t.Fatal(v, err)
	}
	v.Name = "Voluntário Editado"
	v.Status = "inactive"
	v, err = s.SaveVolunteer(testContext, v, false)
	if err != nil {
		t.Fatal(err)
	}
	list, err := s.Volunteers(testContext, "Editado", "inactive")
	if err != nil || len(list) != 1 || list[0].ID != v.ID {
		t.Fatalf("search/inactivate %+v %v", list, err)
	}
	v.Status = "active"
	if _, err = s.SaveVolunteer(testContext, v, false); err != nil {
		t.Fatal(err)
	}
	v.Status = "invalid"
	if _, err = s.SaveVolunteer(testContext, v, false); err == nil {
		t.Fatal("invalid status accepted")
	}
	v.Status = "active"
	v.ID = 999
	if _, err = s.SaveVolunteer(testContext, v, false); err == nil {
		t.Fatal("missing ID accepted")
	}
	if count(t, s, "users") != before {
		t.Fatal("volunteer created auth account")
	}
}

func TestCampaignLifecycleDatesAndCampaignExit(t *testing.T) {
	s, u := fixture(t)
	c := models.Campaign{Title: "Campanha de alimentos", Description: "Coleta de alimentos", StartDate: "2026-11-01", EndDate: "2026-12-31", Contact: "campanhas@example.invalid", NeededItems: "Alimentos"}
	bad := c
	bad.EndDate = "2026-10-01"
	if _, err := s.SaveCampaign(testContext, bad, true); err == nil {
		t.Fatal("invalid range accepted")
	}
	bad = c
	bad.StartDate = "2026-02-30"
	if _, err := s.SaveCampaign(testContext, bad, true); err == nil {
		t.Fatal("impossible date accepted")
	}
	c, err := s.SaveCampaign(testContext, c, true)
	if err != nil || c.Status != "draft" {
		t.Fatal(c, err)
	}
	pub, err := s.PublicCampaigns(testContext)
	if err != nil || len(pub) != 0 {
		t.Fatal("draft public", pub, err)
	}
	c.Title = "Campanha editada"
	c, err = s.SaveCampaign(testContext, c, false)
	if err != nil || c.Title != "Campanha editada" {
		t.Fatal(err)
	}
	if _, err = s.TransitionCampaign(testContext, c.ID, "closed"); err == nil {
		t.Fatal("draft closed")
	}
	c, err = s.TransitionCampaign(testContext, c.ID, "published")
	if err != nil || c.Status != "published" {
		t.Fatal(c, err)
	}
	item := mustItem(t, s)
	if _, err = s.CreateMovement(testContext, movement("entry", item.ID, 1000), u); err != nil {
		t.Fatal(err)
	}
	exit := movement("exit", item.ID, 500)
	exit.Purpose = ""
	exit.CampaignID = &c.ID
	if _, err = s.CreateMovement(testContext, exit, u); err != nil {
		t.Fatal(err)
	}
	pub, err = s.PublicCampaigns(testContext)
	if err != nil || len(pub) != 1 {
		t.Fatal(pub, err)
	}
	c, err = s.TransitionCampaign(testContext, c.ID, "closed")
	if err != nil {
		t.Fatal(err)
	}
	pub, err = s.PublicCampaigns(testContext)
	if err != nil || len(pub) != 0 {
		t.Fatal("closed public", pub, err)
	}
	if _, err = s.TransitionCampaign(testContext, c.ID, "published"); err == nil {
		t.Fatal("closed reopened")
	}
	if _, err = s.SaveCampaign(testContext, c, false); err == nil {
		t.Fatal("closed edited")
	}
	if _, err = s.CreateMovement(testContext, exit, u); err == nil {
		t.Fatal("exit linked to closed campaign")
	}
}
