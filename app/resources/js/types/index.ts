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

export interface SharedProps {
    name: string;
    user: { id: number; name: string; personalColor: string; familyColor: string } | null;
    workspaces: Workspace[] | null;
    [key: string]: unknown;
}
