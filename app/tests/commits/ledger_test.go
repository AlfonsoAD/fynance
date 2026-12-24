// Package commits_test uses real commits, which deferred triggers and concurrency need.
package commits_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/bootstrap"
	"app/internal/ledger"
)

var today = date.Date{Year: 2027, Month: 1, Day: 14}

type world struct {
	ctx                            context.Context
	alice, bob                     int64
	personal, family               uuid.UUID
	bank, cash, card, food, giving uuid.UUID
	fund, received                 uuid.UUID
}

func newWorld(t *testing.T) world {
	t.Helper()
	dsn := os.Getenv("COMMITS_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://fynance:solo-desarrollo@127.0.0.1:5442/fynance_commits"
	}
	if !strings.Contains(dsn, "_commits") {
		t.Fatal("COMMITS_DATABASE_URL must name a *_commits database")
	}
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"DATABASE_URL": dsn, "SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync"}))
	ctx := client.Context()
	m := world{ctx: ctx}
	user := func(n string) int64 {
		return one[int64](t, ctx, `insert into users (name, email, password) values (?, ?, 'x') returning id`, n, uuid.New().String()+"@example.test")
	}
	workspace := func(kind string, owner int64) uuid.UUID {
		id := one[uuid.UUID](t, ctx, `insert into workspaces (name, kind, owner_id) values (?, ?, ?) returning id`, kind, kind, owner)
		one[uuid.UUID](t, ctx, `insert into workspace_members (workspace_id, user_id, role) values (?, ?, 'owner') returning id`, id, owner)
		return id
	}
	account := func(w uuid.UUID, n, kind, sub string) uuid.UUID {
		return one[uuid.UUID](t, ctx, `insert into accounts (workspace_id, name, kind, subtype) values (?, ?, ?, ?) returning id`, w, n, kind, sub)
	}
	m.alice, m.bob = user("Alice"), user("Bob")
	m.personal, m.family = workspace("personal", m.alice), workspace("family", m.alice)
	m.bank, m.cash = account(m.personal, "Bank", "asset", "bank"), account(m.personal, "Cash", "asset", "cash")
	m.card = account(m.personal, "Card", "liability", "credit")
	m.food, m.giving = account(m.personal, "Food", "expense", "category"), account(m.personal, "Giving", "expense", "category")
	m.fund, m.received = account(m.family, "Fund", "asset", "cash"), account(m.family, "Contributions", "income", "category")
	return m
}

func one[T any](t *testing.T, ctx context.Context, q string, args ...any) T {
	t.Helper()
	v, err := db.SelectOne[T](ctx, q, args...)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func (m world) movement(kind string, lines ...ledger.Line) ledger.Movement {
	return ledger.Movement{WorkspaceID: m.personal, Kind: kind, OccurredOn: today, Lines: lines}
}

func (m world) post(t *testing.T, movs ...ledger.Movement) []uuid.UUID {
	t.Helper()
	ids, err := ledger.Post(m.ctx, m.alice, uuid.New(), "test", movs...)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func (m world) balance(t *testing.T, w, c uuid.UUID, want string) {
	t.Helper()
	got, err := ledger.Balance(m.ctx, w, c, today)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != want {
		t.Errorf("balance %s, want %s", got, want)
	}
}

func (m world) contribution(n string) []ledger.Movement {
	x := numeric.MustParse(n)
	return []ledger.Movement{
		m.movement("contribution", ledger.Debit(m.giving, x), ledger.Credit(m.bank, x)),
		{WorkspaceID: m.family, Kind: "contribution", OccurredOn: today, Lines: []ledger.Line{ledger.Debit(m.fund, x), ledger.Credit(m.received, x)}},
	}
}

func fails(t *testing.T, err error, text string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), text) {
		t.Errorf("got error %v, want one containing %q", err, text)
	}
}

func TestExactDecimals(t *testing.T) {
	m := newWorld(t)
	for _, n := range []string{"0.10", "0.2"} {
		m.post(t, m.movement("expense", ledger.Debit(m.food, numeric.MustParse(n)), ledger.Credit(m.cash, numeric.MustParse(n))))
	}
	m.balance(t, m.personal, m.food, "0.30")
	huge := numeric.MustParse("999999999999999999.99")
	m.post(t, m.movement("transfer", ledger.Debit(m.bank, huge), ledger.Credit(m.card, huge)))
	m.balance(t, m.personal, m.bank, "999999999999999999.99")

	_, err := ledger.Post(m.ctx, m.alice, uuid.New(), "x", m.movement("expense",
		ledger.Debit(m.food, numeric.MustParse("1.005")), ledger.Credit(m.bank, numeric.MustParse("1.005"))))
	if !errors.Is(err, ledger.ErrInvalidLine) {
		t.Errorf("accepted sub-cent amount: %v", err)
	}
}

func TestCardPurchaseAndPaymentCountOnce(t *testing.T) {
	m := newWorld(t)
	x := numeric.MustParse("400")
	m.post(t, m.movement("expense", ledger.Debit(m.food, x), ledger.Credit(m.card, x)))
	m.post(t, m.movement("card_payment", ledger.Debit(m.card, x), ledger.Credit(m.bank, x)))
	m.balance(t, m.personal, m.food, "400.00")
	m.balance(t, m.personal, m.card, "0.00")
	m.balance(t, m.personal, m.bank, "-400.00")
}

func TestConcurrentDuplicatesPostOnce(t *testing.T) {
	m := newWorld(t)
	key, movs := uuid.New(), m.contribution("800")
	const n = 12
	var wg sync.WaitGroup
	res, errs := make([][]uuid.UUID, n), make([]error, n)
	for i := range n {
		wg.Go(func() { res[i], errs[i] = ledger.Post(m.ctx, m.alice, key, "contribution", movs...) })
	}
	wg.Wait()
	for i := range n {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		if len(res[i]) != 2 || res[i][0] != res[0][0] || res[i][1] != res[0][1] {
			t.Fatalf("results differ: %v and %v", res[0], res[i])
		}
	}
	m.balance(t, m.personal, m.bank, "-800.00")
	m.balance(t, m.family, m.fund, "800.00")

	if _, err := ledger.Post(m.ctx, m.alice, key, "contribution", m.contribution("900")...); !errors.Is(err, ledger.ErrKeyReused) {
		t.Errorf("key reused with different data: %v", err)
	}
}

func TestSecondMovementFailureRollsBackAll(t *testing.T) {
	m := newWorld(t)
	key, movs := uuid.New(), m.contribution("800")
	movs[1].Kind = "unknown-kind"
	_, err := ledger.Post(m.ctx, m.alice, key, "contribution", movs...)
	fails(t, err, "transactions_kind_check")
	m.balance(t, m.personal, m.bank, "0.00")
	if n := one[int64](t, m.ctx, `select count(*) from idempotency_requests where key = ?`, key); n != 0 {
		t.Error("failed operation consumed the key")
	}
	if _, err := ledger.Post(m.ctx, m.alice, key, "contribution", m.contribution("800")...); err != nil {
		t.Errorf("retry rejected: %v", err)
	}
}

func TestConcurrentOpposingTransfers(t *testing.T) {
	m := newWorld(t)
	unit := numeric.MustParse("1")
	var wg sync.WaitGroup
	errs := make([]error, 40)
	for i := range errs {
		a, b := m.bank, m.cash
		if i%2 == 1 {
			a, b = b, a
		}
		wg.Go(func() {
			_, errs[i] = ledger.Post(m.ctx, m.alice, uuid.New(), "transfer", m.movement("transfer", ledger.Debit(a, unit), ledger.Credit(b, unit)))
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	m.balance(t, m.personal, m.bank, "0.00")
	m.balance(t, m.personal, m.cash, "0.00")
}

func TestWorkspaceIsolation(t *testing.T) {
	m := newWorld(t)
	x := numeric.MustParse("10")
	if _, err := ledger.Post(m.ctx, m.bob, uuid.New(), "x", m.movement("expense", ledger.Debit(m.food, x), ledger.Credit(m.bank, x))); !errors.Is(err, ledger.ErrForbidden) {
		t.Errorf("Bob wrote to Alice's workspace: %v", err)
	}
	if _, err := ledger.Post(m.ctx, m.alice, uuid.New(), "x", m.movement("expense", ledger.Debit(m.food, x), ledger.Credit(m.fund, x))); !errors.Is(err, ledger.ErrInvalidLine) {
		t.Errorf("accepted a foreign account: %v", err)
	}
	id := m.draft(t)
	_, err := db.Exec(m.ctx, `insert into transaction_entries (workspace_id, transaction_id, account_id, debit) values (?, ?, ?, 1)`, m.personal, id, m.fund)
	fails(t, err, "foreign key")
}

func (m world) draft(t *testing.T) uuid.UUID {
	t.Helper()
	req := one[uuid.UUID](t, m.ctx, `insert into idempotency_requests (actor_id, key, operation, request_hash) values (?, ?, 'sql', 'x') returning id`, m.alice, uuid.New())
	return one[uuid.UUID](t, m.ctx, `insert into transactions (workspace_id, request_id, kind, occurred_on, created_by) values (?, ?, 'expense', ?, ?) returning id`, m.personal, req, today, m.alice)
}

func TestPostgresGuardsJournalFromDirectSQL(t *testing.T) {
	m := newWorld(t)
	publish := `update transactions set status = 'posted', posted_at = now() where id = ?`
	entry := `insert into transaction_entries (workspace_id, transaction_id, account_id, debit, credit) values (?, ?, ?, ?, ?)`

	empty := m.draft(t)
	_, err := db.Exec(m.ctx, publish, empty)
	fails(t, err, "unbalanced")

	uneven := m.draft(t)
	err = db.Transaction(m.ctx, func(ctx context.Context) error {
		for _, l := range []struct {
			c    uuid.UUID
			d, h string
		}{{m.food, "10", "0"}, {m.bank, "0", "9.99"}} {
			if _, err := db.Exec(ctx, entry, m.personal, uneven, l.c, numeric.MustParse(l.d), numeric.MustParse(l.h)); err != nil {
				return err
			}
		}
		_, err := db.Exec(ctx, publish, uneven)
		return err
	})
	fails(t, err, "unbalanced")

	x := numeric.MustParse("5")
	id := m.post(t, m.movement("expense", ledger.Debit(m.food, x), ledger.Credit(m.bank, x)))[0]
	for _, q := range []string{
		`update transactions set memo = 'changed' where id = ?`, `delete from transactions where id = ?`,
		`update transaction_entries set debit = debit + 1 where transaction_id = ? and debit > 0`,
		`delete from transaction_entries where transaction_id = ?`} {
		_, err := db.Exec(m.ctx, q, id)
		fails(t, err, "ledger:")
	}
	_, err = db.Exec(m.ctx, entry, m.personal, id, m.food, x, numeric.MustParse("0"))
	fails(t, err, "ledger:")
	_, err = db.Unprepared(m.ctx, `truncate transactions cascade`)
	fails(t, err, "ledger:")
	m.balance(t, m.personal, m.bank, "-5.00")
}
