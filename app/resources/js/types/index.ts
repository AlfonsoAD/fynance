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

export type MovementType = 'expense' | 'income' | 'transfer' | 'refund';

export interface MonthSummary {
    in: string;
    out: string;
    spent_days: number[];
}

export interface SharedProps {
    name: string;
    user: { id: number; name: string; personalColor: string; familyColor: string } | null;
    workspaces: Workspace[] | null;
    [key: string]: unknown;
}
