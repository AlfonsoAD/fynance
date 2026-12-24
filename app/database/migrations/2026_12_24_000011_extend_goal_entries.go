package migrations

import (
	"context"

	"go.laravel.com/db"
)

func extendGoalEntries(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
alter table goal_entries drop constraint goal_entries_kind_check, drop constraint goal_entries_check,
  add column refunded_entry_id uuid references goal_entries(id),
  add check (kind in ('reserve','release','spend','refund','move_out','move_in')),
  add check ((kind in ('reserve','release')) = (transaction_id is null)),
  add check ((kind = 'refund') = (refunded_entry_id is not null));
create index goal_entries_refunded on goal_entries (refunded_entry_id) where refunded_entry_id is not null;

create or replace view goal_balances as
select e.goal_id, e.workspace_id, e.account_workspace_id, e.account_id, g.closed_at is not null as closed,
  (case when e.account_workspace_id = e.workspace_id or exists (select 1 from workspace_members m
      where m.workspace_id = e.workspace_id and m.user_id = o.owner_id and m.revoked_at is null)
    then sum(case when e.kind in ('reserve','refund','move_in') then e.amount else -e.amount end) else 0 end)::numeric(20,2) as held,
  coalesce(sum(case e.kind when 'spend' then e.amount when 'refund' then -e.amount end), 0)::numeric(20,2) as used
from goal_entries e
join goals g on g.id = e.goal_id
join workspaces o on o.id = e.account_workspace_id
where e.reversed_at is null
group by e.goal_id, e.workspace_id, e.account_workspace_id, e.account_id, g.closed_at, o.owner_id;

-- What each goal purchase paid by card still costs, once refunds to that same card are taken off.
create view goal_card_spends as
select e.id as entry_id, e.goal_id, e.account_workspace_id, e.account_id, c.account_id as card_id, t.id as transaction_id, t.occurred_on,
  (e.amount - coalesce((select sum(r.amount) from goal_entries r
      join transaction_entries d on d.transaction_id = r.transaction_id and d.debit > 0 and d.account_id = c.account_id
      where r.refunded_entry_id = e.id and r.reversed_at is null), 0))::numeric(20,2) as amount
from goal_entries e
join transactions t on t.id = e.transaction_id
join transaction_entries c on c.transaction_id = t.id and c.credit > 0
join accounts a on a.id = c.account_id and a.kind = 'liability'
where e.kind = 'spend' and e.reversed_at is null;

-- Payments cover the oldest charges first, so a purchase is still owed as far as the debt exceeds what was charged after it.
create view goal_card_debts as
select s.*,
  (select coalesce(sum(x.credit - x.debit), 0) from transaction_entries x join transactions t on t.id = x.transaction_id
    where x.account_id = s.card_id and t.status = 'posted')::numeric(20,2) as debt,
  ((select coalesce(sum(x.credit), 0) from transaction_entries x join transactions t on t.id = x.transaction_id
      where x.account_id = s.card_id and t.status = 'posted' and t.kind <> 'reversal' and (t.occurred_on, t.id) > (s.occurred_on, s.transaction_id)
        and not exists (select 1 from transactions r where r.workspace_id = t.workspace_id and r.reversal_of_id = t.id))
    - (select coalesce(sum(r.amount), 0) from goal_entries r join goal_entries o on o.id = r.refunded_entry_id and o.reversed_at is null
        join transactions t on t.id = o.transaction_id
        join transaction_entries x on x.transaction_id = t.id and x.credit > 0 and x.account_id = s.card_id
        join transaction_entries d on d.transaction_id = r.transaction_id and d.debit > 0 and d.account_id = s.card_id
        where r.reversed_at is null and (t.occurred_on, t.id) > (s.occurred_on, s.transaction_id))
    + (select coalesce(sum(o.amount), 0) from goal_card_spends o where o.transaction_id = s.transaction_id and o.entry_id > s.entry_id))::numeric(20,2) as later
from goal_card_spends s;

create view goal_card_holds as
select goal_id, account_workspace_id, account_id, card_id, least(amount, debt - later)::numeric(20,2) as amount
from goal_card_debts where least(amount, debt - later) > 0;
`)
	return err
}
