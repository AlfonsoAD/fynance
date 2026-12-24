package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createLedgerTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, ledgerSQL)
	return err
}

const ledgerSQL = `
create table workspaces (
  id uuid primary key default uuidv7(),
  name text not null check (btrim(name) <> ''),
  kind text not null check (kind in ('personal','family','business')),
  base_currency char(3) not null default 'MXN' check (base_currency = 'MXN'),
  owner_id bigint not null references users(id),
  archived_at timestamptz,
  created_at timestamptz not null default now()
);
create unique index workspaces_one_personal on workspaces (owner_id) where kind = 'personal';

create table workspace_members (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  user_id bigint not null references users(id),
  role text not null check (role in ('owner','admin','member')),
  joined_at timestamptz not null default now(),
  revoked_at timestamptz,
  unique (workspace_id, user_id)
);
create index workspace_members_user on workspace_members (user_id, workspace_id);

create table accounts (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  name text not null check (btrim(name) <> ''),
  kind text not null check (kind in ('asset','liability','income','expense','equity')),
  subtype text not null check (subtype in ('cash','bank','savings','credit','debt','category','contribution','opening','adjustment')),
  currency char(3) not null default 'MXN' check (currency = 'MXN'),
  is_liquid boolean not null default false,
  display_order integer not null default 0,
  archived_at timestamptz,
  created_at timestamptz not null default now(),
  unique (workspace_id, id),
  check ((kind = 'asset' and subtype in ('cash','bank','savings'))
      or (kind = 'liability' and subtype in ('credit','debt'))
      or (kind in ('income','expense') and subtype in ('category','contribution'))
      or (kind = 'equity' and subtype in ('opening','adjustment'))),
  check (not is_liquid or kind = 'asset')
);

create table idempotency_requests (
  id uuid primary key default uuidv7(),
  actor_id bigint not null references users(id),
  key uuid not null,
  operation text not null,
  request_hash text not null,
  created_at timestamptz not null default now(),
  unique (actor_id, key)
);

create table transactions (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  request_id uuid not null references idempotency_requests(id),
  kind text not null check (kind in ('income','expense','transfer','card_payment','refund','opening','adjustment','contribution','payment','reversal')),
  status text not null default 'draft' check (status in ('draft','posted')),
  occurred_on date not null,
  memo text,
  created_by bigint not null references users(id),
  posted_at timestamptz,
  reversal_of_id uuid,
  replaces_id uuid,
  created_at timestamptz not null default now(),
  unique (workspace_id, id),
  foreign key (workspace_id, reversal_of_id) references transactions (workspace_id, id),
  foreign key (workspace_id, replaces_id) references transactions (workspace_id, id),
  check ((status = 'posted') = (posted_at is not null)),
  check ((kind = 'reversal') = (reversal_of_id is not null))
);
create unique index transactions_one_reversal on transactions (workspace_id, reversal_of_id) where reversal_of_id is not null;
create index transactions_history on transactions (workspace_id, occurred_on desc, id);
create index transactions_request on transactions (request_id);

create table transaction_entries (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null,
  transaction_id uuid not null,
  account_id uuid not null,
  debit numeric(20,2) not null default 0,
  credit numeric(20,2) not null default 0,
  foreign key (workspace_id, transaction_id) references transactions (workspace_id, id),
  foreign key (workspace_id, account_id) references accounts (workspace_id, id),
  check ((debit > 0 and credit = 0) or (credit > 0 and debit = 0))
);
create index transaction_entries_account on transaction_entries (workspace_id, account_id, transaction_id);
create index transaction_entries_transaction on transaction_entries (workspace_id, transaction_id);

create function ledger_guard_transaction() returns trigger language plpgsql as $$
begin
  if old.status = 'posted' then
    raise exception 'ledger: posted transactions are immutable' using errcode = 'restrict_violation';
  end if;
  if tg_op = 'DELETE' then return old; end if;
  return new;
end $$;
create trigger transactions_immutable before update or delete on transactions
  for each row execute function ledger_guard_transaction();

create function ledger_guard_entry() returns trigger language plpgsql as $$
declare tx uuid; st text;
begin
  foreach tx in array case tg_op when 'INSERT' then array[new.transaction_id]
                                 when 'DELETE' then array[old.transaction_id]
                                 else array[old.transaction_id, new.transaction_id] end loop
    select status into st from transactions where id = tx for share;
    if st = 'posted' then
      raise exception 'ledger: posted entries are immutable' using errcode = 'restrict_violation';
    end if;
  end loop;
  if tg_op = 'DELETE' then return old; end if;
  return new;
end $$;
create trigger transaction_entries_immutable before insert or update or delete on transaction_entries
  for each row execute function ledger_guard_entry();

create function ledger_block_truncate() returns trigger language plpgsql as $$
begin
  raise exception 'ledger: the journal cannot be truncated' using errcode = 'restrict_violation';
end $$;
create trigger transactions_no_truncate before truncate on transactions execute function ledger_block_truncate();
create trigger transaction_entries_no_truncate before truncate on transaction_entries execute function ledger_block_truncate();

create function ledger_check_balance() returns trigger language plpgsql as $$
declare n integer; d numeric; c numeric;
begin
  select count(*), coalesce(sum(debit),0), coalesce(sum(credit),0) into n, d, c
    from transaction_entries where transaction_id = new.id;
  if n < 2 or d <> c then
    raise exception 'ledger: unbalanced transaction (% entries, debit %, credit %)', n, d, c using errcode = 'check_violation';
  end if;
  return null;
end $$;
create constraint trigger transactions_balanced after insert or update on transactions
  deferrable initially deferred for each row when (new.status = 'posted') execute function ledger_check_balance();
`
