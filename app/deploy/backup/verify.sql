select 'movements ' || count(*) || ', entries ' || (select count(*) from transaction_entries) from transactions;
select 'balances ' || md5(coalesce(string_agg(account_id || ':' || balance, ',' order by account_id), ''))
from (select account_id, sum(debit - credit) as balance from transaction_entries group by account_id) b;
do $$
begin
  if exists (select 1 from transaction_entries group by transaction_id having sum(debit) <> sum(credit)) then
    raise exception 'unbalanced movements found';
  end if;
  if (select count(*) from pg_trigger where not tgisinternal and tgenabled = 'O') < 5 then
    raise exception 'journal triggers are missing';
  end if;
end $$;
select 'ok';
