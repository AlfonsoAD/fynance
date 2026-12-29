<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import DebtRow from '@/components/DebtRow.vue';
import GoalRow from '@/components/GoalRow.vue';
import MonthRuler from '@/components/MonthRuler.vue';
import MovementRow from '@/components/MovementRow.vue';
import TurnRow from '@/components/TurnRow.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { adviceText } from '@/lib/advice';
import { dueNote, inCurrency } from '@/lib/bills';
import { cardNote } from '@/lib/cards';
import { monthLabel } from '@/lib/dates';
import { goalStatus } from '@/lib/goals';
import { compareMoney, formatMoney } from '@/lib/money';
import { owes, statusNote } from '@/lib/contributions';
import type {
    Account,
    Advice,
    Card,
    ChoreSummary,
    ContributionStatus,
    Debt,
    Goal,
    Member,
    MonthSummary,
    Movement,
    Occurrence,
    Workspace,
} from '@/types';

const props = defineProps<{
    workspace: Workspace;
    accounts: Account[];
    advice: Advice[];
    available: string;
    members?: Member[];
    contribution?: ContributionStatus | null;
    chores?: ChoreSummary;
    month: MonthSummary;
    recent: Movement[];
    cards: Card[];
    due: Occurrence[];
    goals: Goal[];
    debts: Debt[];
    reserved: string;
    reservedForCards: string;
    free: string;
    budget: { planned: boolean; remaining: string; month: string };
    today: string;
}>();

const base = computed(() => `/w/${props.workspace.id}`);
const isFamily = computed(() => props.workspace.kind === 'family');
const canManage = computed(() => props.workspace.role !== 'member');
const liquid = computed(() => props.accounts.filter((a) => a.is_liquid));
const savings = computed(() => props.accounts.filter((a) => !a.is_liquid && a.subtype !== 'credit'));
const budgetNote = computed(() => {
    const { planned, remaining } = props.budget;
    if (!planned) return 'Hacer uno';
    return remaining.startsWith('-')
        ? `Superado por ${formatMoney(remaining.slice(1))}`
        : `Quedan ${formatMoney(remaining)}`;
});
const setAside = computed(() =>
    [
        { amount: props.reserved, use: 'para metas' },
        { amount: props.reservedForCards, use: 'para pagar tarjetas' },
    ]
        .filter((s) => compareMoney(s.amount, '0.00') > 0)
        .map((s) => `${formatMoney(s.amount)} ${s.use}`),
);
const todo = computed(() => [...(props.chores?.mine ?? []), ...(props.chores?.open ?? [])]);
const choreError = computed(() => (usePage().props.errors as Record<string, string> | undefined)?.turn);
const tips = computed(() => props.advice.map(adviceText));
const total = computed(() => formatMoney(props.available).split('.'));
</script>

<template>
    <AppLayout
        :title="isFamily ? 'Dinero del hogar' : 'Dinero disponible'"
        :workspace="workspace"
        section="home"
        compact
    >
        <template #hero>
            <div
                v-if="accounts.length"
                class="grid gap-x-14 gap-y-3.5 md:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)] md:items-end"
            >
                <div>
                    <p
                        class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,9vw,104px)]"
                    >
                        {{ total[0] }}<small class="text-[0.5em] tracking-normal">.{{ total[1] }}</small>
                    </p>
                    <p v-if="setAside.length" class="mt-2 font-semibold tabular-nums">
                        Apartados: {{ setAside.join(' y ') }}.
                        {{
                            free.startsWith('-')
                                ? `Apartaste ${formatMoney(free.slice(1))} de más.`
                                : `Libres: ${formatMoney(free)}`
                        }}
                    </p>
                    <p class="mt-2 font-semibold tabular-nums">
                        Este mes entró {{ formatMoney(month.in) }} y salió {{ formatMoney(month.out)
                        }}{{
                            compareMoney(month.debts, '0.00') > 0
                                ? `. Además pagaste ${formatMoney(month.debts)} de deudas`
                                : ''
                        }}
                    </p>
                </div>
                <ul>
                    <li v-for="account in liquid" :key="account.id" class="border-t border-ink/30 py-1.5">
                        <span class="flex justify-between gap-4">
                            <span>{{ account.name }}</span
                            ><span class="tabular-nums">{{ formatMoney(account.balance) }}</span>
                        </span>
                        <span v-if="account.balance.startsWith('-')" class="text-[15px] font-semibold"
                            >Revisa si falta un movimiento.</span
                        >
                    </li>
                </ul>
                <MonthRuler class="md:col-span-2" :today="today" :spent-days="month.spent_days" />
            </div>
            <p v-else class="mt-1 text-[30px] leading-tight font-extrabold md:text-[40px]">Aún no hay cuentas</p>
        </template>

        <section v-if="chores && (chores.started || canManage)" class="pt-6">
            <div class="section-title flex items-baseline justify-between">
                <h2>Quehaceres de hoy</h2>
                <Link
                    v-if="chores.started"
                    :href="`${base}/chores`"
                    class="text-[17px] font-semibold underline underline-offset-4"
                    >Ver todo</Link
                >
            </div>
            <p v-if="choreError" role="alert" class="pt-3 font-semibold text-out">{{ choreError }}</p>
            <Link v-if="chores.asked" :href="`${base}/chores`" class="row group">
                <span class="font-semibold group-hover:underline"
                    >Te piden {{ chores.asked === 1 ? 'un favor' : `${chores.asked} favores` }}</span
                >
                <span class="amount">Responder</span>
            </Link>
            <ul v-if="todo.length">
                <TurnRow
                    v-for="t in todo"
                    :key="t.id"
                    :turn="t"
                    :base="base"
                    :me="chores.me"
                    :today="today"
                    can-finish
                    from-home
                />
            </ul>
            <p v-else-if="chores.started && !chores.asked" class="pt-3">Hoy no te toca nada.</p>
            <Link v-if="!chores.started" :href="`${base}/chores/create`" class="link mt-1.5"
                >Repartir los quehaceres</Link
            >
        </section>
        <div v-if="!accounts.length" class="max-w-[560px] pt-5">
            <template v-if="canManage">
                <p>Agrega dónde está {{ isFamily ? 'el dinero del hogar' : 'tu dinero' }} y cuánto hay hoy.</p>
                <Link :href="`/w/${workspace.id}/accounts`" class="btn-primary mt-5">Agregar la primera cuenta</Link>
            </template>
            <p v-else>Quien administra el hogar todavía no agrega el fondo.</p>
        </div>
        <div v-else class="columns">
            <div class="pt-5">
                <Link :href="`${base}/movements/create`" class="btn-primary"
                    >Registrar gasto{{ isFamily ? ' del hogar' : '' }}</Link
                >
                <div class="mt-1.5 flex flex-wrap gap-x-6">
                    <Link :href="`${base}/movements/create?type=income`" class="link">Registrar ingreso</Link>
                    <Link v-if="accounts.length > 1" :href="`${base}/movements/create?type=transfer`" class="link">
                        {{ cards.length ? 'Mover dinero o pagar tarjeta' : 'Mover dinero' }}
                    </Link>
                </div>
                <section v-if="tips.length" class="mt-6">
                    <h2 class="section-title">Recomendaciones</h2>
                    <ul>
                        <li v-for="tip in tips" :key="tip.title">
                            <Link :href="`${base}/${tip.path}`" class="row group">
                                <span class="min-w-0 wrap-anywhere">
                                    <span
                                        class="block font-semibold group-hover:underline"
                                        :class="{ 'text-out': tip.urgent }"
                                        >{{ tip.title }}</span
                                    >
                                    <span class="text-[15px] text-muted tabular-nums">{{ tip.detail }}</span>
                                </span>
                            </Link>
                        </li>
                    </ul>
                </section>
                <Link v-if="contribution" :href="`${base}/contributions`" class="row group mt-5 border-t">
                    <span>
                        <span class="block font-semibold group-hover:underline">Tu aportación</span>
                        <span class="text-[15px] text-muted">{{ statusNote(contribution, today) }}</span>
                    </span>
                    <span class="amount">{{
                        owes(contribution) ? `Faltan ${formatMoney(contribution.owed)}` : 'Aportar'
                    }}</span>
                </Link>
                <Link
                    v-if="budget.planned || canManage"
                    :href="`${base}/budget`"
                    class="row group"
                    :class="{ 'mt-5 border-t': !contribution }"
                >
                    <span class="font-semibold group-hover:underline"
                        >Presupuesto de {{ monthLabel(budget.month).split(' ')[0]!.toLowerCase() }}</span
                    >
                    <span class="amount">{{ budgetNote }}</span>
                </Link>
                <Link
                    v-if="goals.length || canManage"
                    :href="goals.length ? `${base}/goals` : `${base}/goals/create`"
                    class="row group md:hidden"
                >
                    <span class="min-w-0">
                        <span class="block font-semibold group-hover:underline">Metas</span>
                        <span v-if="goals[0]" class="text-[15px] text-muted wrap-anywhere"
                            >{{ goals[0].name }}: {{ goalStatus(goals[0]).toLowerCase() }}</span
                        >
                    </span>
                    <span class="amount">{{ goals.length ? 'Ver' : 'Crear una' }}</span>
                </Link>
                <Link v-if="due[0]" :href="`${base}/bills`" class="row group">
                    <span class="min-w-0 wrap-anywhere">
                        <span class="block font-semibold group-hover:underline"
                            >{{ due[0].due_on < today ? 'Pago vencido' : 'Próximo pago' }}: {{ due[0].name }}</span
                        >
                        <span
                            class="text-[15px]"
                            :class="due[0].due_on < today ? 'font-semibold text-out' : 'text-muted'"
                            >{{ dueNote(due[0], today) }}</span
                        >
                    </span>
                    <span class="amount">{{ inCurrency(due[0].remaining, due[0].currency) }}</span>
                </Link>
                <section class="mt-8">
                    <div class="section-title flex items-baseline justify-between">
                        <h2>Lo último</h2>
                        <Link :href="`${base}/history`" class="text-[17px] font-semibold underline underline-offset-4"
                            >Ver todo</Link
                        >
                    </div>
                    <ul>
                        <MovementRow
                            v-for="movement in recent"
                            :key="movement.id"
                            :movement="movement"
                            :workspace="workspace"
                            :today="today"
                            show-date
                        />
                    </ul>
                    <p v-if="!recent.length" class="pt-3">Aún no hay movimientos.</p>
                </section>
            </div>
            <div class="pt-9 md:pt-8">
                <section v-if="goals.length || canManage" class="mb-9 max-md:hidden">
                    <div class="section-title flex items-baseline justify-between">
                        <h2>Metas</h2>
                        <Link
                            v-if="goals.length"
                            :href="`${base}/goals`"
                            class="text-[17px] font-semibold underline underline-offset-4"
                            >Ver todas</Link
                        >
                    </div>
                    <ul v-if="goals.length">
                        <GoalRow
                            v-for="goal in goals"
                            :key="goal.id"
                            :goal="goal"
                            :href="`${base}/goals/${goal.id}`"
                            :today="today"
                        />
                    </ul>
                    <Link v-else :href="`${base}/goals/create`" class="link mt-1.5">Crear una meta</Link>
                </section>
                <section v-if="cards.length" class="mb-9">
                    <h2 class="section-title">Tarjetas</h2>
                    <ul>
                        <li v-for="card in cards" :key="card.id">
                            <Link :href="`${base}/cards/${card.id}`" class="row group">
                                <span class="min-w-0">
                                    <span class="block font-semibold group-hover:underline">{{ card.name }}</span>
                                    <span class="text-[15px] text-muted">{{ cardNote(card, today) }}</span>
                                </span>
                                <span class="amount">Debes {{ formatMoney(card.balance) }}</span>
                            </Link>
                        </li>
                    </ul>
                </section>
                <section v-if="debts.length" class="mb-9">
                    <div class="section-title flex items-baseline justify-between">
                        <h2>Deudas y préstamos</h2>
                        <Link :href="`${base}/debts`" class="text-[17px] font-semibold underline underline-offset-4"
                            >Ver todo</Link
                        >
                    </div>
                    <ul>
                        <DebtRow v-for="d in debts" :key="d.id" :debt="d" :href="`${base}/debts/${d.id}`" />
                    </ul>
                </section>
                <section v-if="savings.length" class="mb-9">
                    <h2 class="section-title">Ahorro</h2>
                    <ul>
                        <li v-for="account in savings" :key="account.id" class="row">
                            <span class="font-semibold">{{ account.name }}</span>
                            <span class="amount">{{ formatMoney(account.balance) }}</span>
                        </li>
                    </ul>
                </section>
                <section v-if="members">
                    <h2 class="section-title">Quiénes participan</h2>
                    <ul>
                        <li v-for="member in members" :key="member.id" class="row font-semibold">{{ member.name }}</li>
                    </ul>
                </section>
                <Link :href="`${base}/accounts`" class="link mt-2">Ver cuentas</Link>
            </div>
        </div>
    </AppLayout>
</template>
