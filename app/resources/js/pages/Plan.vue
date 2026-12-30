<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { dueNote, inCurrency } from '@/lib/bills';
import { cardNote } from '@/lib/cards';
import { owes, statusNote } from '@/lib/contributions';
import { monthLabel } from '@/lib/dates';
import { debtStatus } from '@/lib/debts';
import { goalStatus } from '@/lib/goals';
import { formatMoney } from '@/lib/money';
import type { Card, ContributionStatus, Debt, Goal, Occurrence, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    budget: { planned: boolean; remaining: string; month: string };
    due: Occurrence[];
    goals: Goal[];
    debts: Debt[];
    cards: Card[];
    contribution?: ContributionStatus | null;
    today: string;
}>();

interface Item {
    path: string;
    label: string;
    note: string;
    amount?: string;
    late?: boolean;
}

const base = computed(() => `/w/${props.workspace.id}`);
const more = (list: unknown[]) => (list.length > 1 ? ` y ${list.length - 1} más` : '');

const budgetItem = computed<Item>(() => {
    const { planned, remaining, month } = props.budget;
    const over = remaining.startsWith('-');
    return {
        path: 'budget',
        label: 'Presupuesto',
        note: planned ? monthLabel(month) : 'Cuánto quieres gastar al mes',
        amount: planned
            ? over
                ? `Superado por ${formatMoney(remaining.slice(1))}`
                : `Quedan ${formatMoney(remaining)}`
            : undefined,
    };
});
const billsItem = computed<Item>(() => {
    const next = props.due[0];
    return {
        path: 'bills',
        label: 'Próximos pagos',
        note: next
            ? `${next.name}: ${dueNote(next, props.today).toLowerCase()}`
            : 'Renta, servicios y lo que se repite',
        amount: next && inCurrency(next.remaining, next.currency),
        late: !!next && next.due_on < props.today,
    };
});
const contributionsItem = computed<Item>(() => {
    const status = props.contribution;
    return {
        path: 'contributions',
        label: 'Aportaciones',
        note: status ? statusNote(status, props.today) : 'Cuánto pone cada quien y qué falta',
        amount: status && owes(status) ? `Faltan ${formatMoney(status.owed)}` : undefined,
    };
});
const goalsItem = computed<Item>(() => {
    const first = props.goals[0];
    return {
        path: 'goals',
        label: 'Metas',
        note: first
            ? `${first.name}: ${goalStatus(first).toLowerCase()}${more(props.goals)}`
            : 'Para qué estás juntando y cuánto llevas',
    };
});
const debtsItem = computed<Item>(() => {
    const first = props.debts[0];
    return {
        path: 'debts',
        label: 'Deudas y préstamos',
        note: first ? `${first.name}: ${debtStatus(first)}${more(props.debts)}` : 'Lo que debes y lo que te deben',
    };
});
const items = computed(() => [
    budgetItem.value,
    billsItem.value,
    ...(props.workspace.kind === 'family' ? [contributionsItem.value] : []),
    goalsItem.value,
    debtsItem.value,
]);
</script>

<template>
    <AppLayout title="Plan" :workspace="workspace" section="plan">
        <div class="max-w-[640px]">
            <ul class="pt-2">
                <li v-for="item in items" :key="item.path">
                    <Link :href="`${base}/${item.path}`" class="row group">
                        <span class="min-w-0 wrap-anywhere">
                            <span class="block font-semibold group-hover:underline">{{ item.label }}</span>
                            <span
                                class="text-[15px] tabular-nums"
                                :class="item.late ? 'font-semibold text-out' : 'text-muted'"
                                >{{ item.note }}</span
                            >
                        </span>
                        <span v-if="item.amount" class="amount">{{ item.amount }}</span>
                    </Link>
                </li>
            </ul>
            <section v-if="cards.length" class="mt-9">
                <h2 class="section-title">Tarjetas</h2>
                <ul>
                    <li v-for="card in cards" :key="card.id">
                        <Link :href="`${base}/cards/${card.id}`" class="row group">
                            <span class="min-w-0 wrap-anywhere">
                                <span class="block font-semibold group-hover:underline">{{ card.name }}</span>
                                <span class="text-[15px] text-muted">{{ cardNote(card, today) }}</span>
                            </span>
                            <span class="amount">Debes {{ formatMoney(card.balance) }}</span>
                        </Link>
                    </li>
                </ul>
            </section>
        </div>
    </AppLayout>
</template>
