export type SpaceKind = 'personal' | 'family';

export interface Workspace {
    id: string;
    name: string;
    kind: SpaceKind;
    role: 'owner' | 'admin' | 'member';
}

export interface Account {
    id: string;
    name: string;
    subtype: 'cash' | 'bank' | 'savings' | 'credit' | 'debt';
    is_liquid: boolean;
    balance: string;
}

export interface Category {
    id: string;
    name: string;
    direction: 'expense' | 'income';
}

export interface Member {
    id: string;
    user_id: number;
    name: string;
    role: Workspace['role'];
}

export interface Invitation {
    id: string;
    workspace_name: string;
    email: string;
    role: 'admin' | 'member';
}

export interface Movement {
    id: string;
    kind: string;
    occurred_on: string;
    memo: string;
    author: string;
    amount: string;
    debit_id: string;
    debit_name: string;
    credit_id: string;
    credit_name: string;
    canceled: boolean;
    cancel_reason: string;
    corrected: boolean;
    concept_id: string | null;
    concept: string;
    goal_id: string | null;
    goal: string;
    contributor: string;
    household_id: string | null;
    debt_id: string | null;
    replaces: string | null;
    replaced_by: string | null;
}

export interface Card {
    id: string;
    name: string;
    balance: string;
    settings: { closing_day: number; payment_days: number } | null;
    cycle: {
        closed_on: string;
        due_on: string;
        next_closes_on: string;
        statement: string | null;
        confirmed: boolean;
        paid: string;
        remaining: string | null;
        purchases: string;
    } | null;
}

export interface ContributionStatus {
    member_id: string;
    user_id: number;
    name: string;
    owed: string;
    owed_since: string | null;
    next_amount: string | null;
    next_on: string | null;
    credit: string;
}

export interface Contribution {
    id: string;
    name: string;
    amount: string;
    occurred_on: string;
    fund: string;
    received: boolean;
    canceled: boolean;
    can_cancel: boolean;
}

export interface ContributionPlan {
    id: string;
    method: 'equal' | 'fixed' | 'weighted';
    frequency: string;
    anchor_on: string;
    total_target: string | null;
    shares: { member_id: string; name: string; amount: string; weight: number | null }[];
}

export interface Occurrence {
    id: string;
    schedule_id: string;
    name: string;
    due_on: string;
    currency: string;
    amount: string;
    paid: string;
    remaining: string;
    paid_on: string | null;
    skipped: boolean;
}

export interface Schedule {
    id: string;
    name: string;
    amount: string;
    currency: string;
    frequency: string;
    interval: number;
    category_id: string;
    concept_id: string | null;
    next_on: string | null;
}

export interface BillPayment {
    id: string;
    movement_id: string;
    occurred_on: string;
    account: string;
    amount: string;
    applied: string;
}

export interface Reconciliation {
    id: string;
    as_of: string;
    book: string;
    observed: string;
    note: string;
    author: string;
}

export interface Concept {
    id: string;
    name: string;
    category_id: string;
}

export interface Goal {
    id: string;
    name: string;
    target: string;
    target_on: string | null;
    closed: boolean;
    held: string;
    used: string;
    saved: string;
    missing: string;
    percent: number;
    pace: { amount: string; every: 'week' | 'month' } | null;
}

export interface GoalOption {
    id: string;
    name: string;
    held: string;
    used: string;
}

export interface GoalHolding {
    goal_id: string;
    goal_workspace_id: string;
    goal: string;
    account_id: string;
    amount: string;
}

export interface Debt {
    id: string;
    name: string;
    direction: 'owed' | 'lent';
    currency: string;
    principal: string;
    balance: string;
    interest: string;
    pending: number;
    percent: number;
    started_on: string;
    canceled: boolean;
    installment: Schedule | null;
    next_due: string | null;
}

export interface DebtPayment {
    id: string;
    occurred_on: string;
    account: string;
    pesos: string;
    total: string;
    principal: string | null;
    interest: string | null;
    rate: string | null;
    author: string;
    author_id: number;
}

export interface Advice {
    kind: 'short' | 'over' | 'unpaid' | 'committed' | 'pace' | 'unusual';
    category: string;
    amount: string;
    base: string;
    left: string;
    per_day: string | null;
    percent: number;
    elapsed: number;
    days: number;
    dollars: boolean;
}

export interface Chore {
    id: string;
    name: string;
    effort: number;
    frequency: string;
    days: number[];
    starts_on: string;
    assignment: 'fixed' | 'rotation' | 'anyone';
    members: { id: string; name: string }[];
}

export interface ChoreTurn {
    id: string;
    chore_id: string;
    name: string;
    due_on: string;
    effort: number;
    member_id: string | null;
    member: string;
    asked_id: string | null;
    asked: string;
    declined: string;
    done_by: string | null;
    done_name: string;
    done_on: string | null;
    skipped: boolean;
}

export interface ChoreLoad {
    member_id: string;
    name: string;
    points: number;
    turns: number;
}

export interface ChoreSummary {
    me: string;
    started: boolean;
    mine: ChoreTurn[];
    open: ChoreTurn[];
    asked: number;
}

export type MovementType = 'expense' | 'income' | 'transfer' | 'refund';

export interface MonthSummary {
    in: string;
    out: string;
    debts: string;
    spent_days: number[];
}

export interface SharedProps {
    name: string;
    user: { id: number; name: string; personalColor: string; familyColor: string } | null;
    workspaces: Workspace[] | null;
    [key: string]: unknown;
}
