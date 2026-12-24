package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createDebtTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
alter table accounts drop constraint accounts_subtype_check, drop constraint accounts_check,
  add constraint accounts_subtype_check check (subtype in ('cash','bank','savings','credit','debt','receivable','category','contribution','opening','adjustment')),
  add constraint accounts_check check ((kind = 'asset' and subtype in ('cash','bank','savings','receivable'))
      or (kind = 'liability' and subtype in ('credit','debt'))
      or (kind in ('income','expense') and subtype in ('category','contribution'))
      or (kind = 'equity' and subtype in ('opening','adjustment')));
alter table transactions drop constraint transactions_kind_check,
  add constraint transactions_kind_check check (kind in ('income','expense','transfer','card_payment','refund','opening','adjustment','contribution','payment','reversal',
    'loan_received','loan_given','debt_payment','debt_collection','interest_paid','interest_earned'));

-- The principal is in the debt's own currency. Its account only records the pesos that really moved.
create table debts (
  id uuid primary key,
  workspace_id uuid not null references workspaces(id),
  account_id uuid not null unique,
  direction text not null check (direction in ('owed','lent')),
  currency char(3) not null check (currency in ('MXN','USD')),
  principal numeric(20,2) not null check (principal > 0),
  started_on date not null,
  transaction_id uuid,
  created_by bigint not null references users(id),
  created_at timestamptz not null default now(),
  canceled_at timestamptz,
  unique (workspace_id, id),
  foreign key (workspace_id, account_id) references accounts (workspace_id, id),
  foreign key (workspace_id, transaction_id) references transactions (workspace_id, id)
);

create table debt_payments (
  id uuid primary key,
  workspace_id uuid not null,
  debt_id uuid not null,
  account_id uuid not null,
  occurred_on date not null,
  pesos numeric(20,2) not null check (pesos > 0),
  total numeric(20,2) not null check (total > 0),
  principal numeric(20,2) check (principal >= 0),
  interest numeric(20,2) check (interest >= 0),
  principal_transaction_id uuid,
  interest_transaction_id uuid,
  created_by bigint not null references users(id),
  created_at timestamptz not null default now(),
  reversed_at timestamptz,
  foreign key (workspace_id, debt_id) references debts (workspace_id, id),
  foreign key (workspace_id, account_id) references accounts (workspace_id, id),
  foreign key (workspace_id, principal_transaction_id) references transactions (workspace_id, id),
  foreign key (workspace_id, interest_transaction_id) references transactions (workspace_id, id),
  check ((principal is null) = (interest is null)),
  check (principal is null or principal + interest = total),
  check (principal_transaction_id is not null or interest_transaction_id is not null)
);
create index debt_payments_debt on debt_payments (debt_id) where reversed_at is null;
create index debt_payments_interest on debt_payments (interest_transaction_id);

create view debt_balances as
select d.id as debt_id, d.workspace_id,
  (case when d.canceled_at is null then d.principal - coalesce(sum(p.principal), 0) else 0 end)::numeric(20,2) as balance,
  coalesce(sum(p.interest), 0)::numeric(20,2) as interest,
  count(p.id) as payments,
  count(p.id) filter (where p.principal is null) as pending
from debts d left join debt_payments p on p.debt_id = d.id and p.reversed_at is null
group by d.id;

alter table schedules add column debt_id uuid references debts(id);
create unique index schedules_one_per_debt on schedules (debt_id) where archived_at is null and debt_id is not null;
`)
	return err
}
