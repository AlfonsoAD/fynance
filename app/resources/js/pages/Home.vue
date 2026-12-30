<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import MonthRuler from '@/components/MonthRuler.vue';
import MovementRow from '@/components/MovementRow.vue';
import TodayChores from '@/components/TodayChores.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { attentionItems } from '@/lib/attention';
import { compareMoney, formatMoney } from '@/lib/money';
import type {
    Account,
    Advice,
    Card,
    ChoreSummary,
    ContributionStatus,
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
    contribution?: ContributionStatus | null;
    chores?: ChoreSummary;
    month: MonthSummary;
    recent: Movement[];
    cards: Card[];
    due: Occurrence[];
    reserved: string;
    reservedForCards: string;
    free: string;
    spentPercent: string | null;
    today: string;
}>();

const base = computed(() => `/w/${props.workspace.id}`);
const isFamily = computed(() => props.workspace.kind === 'family');
const canManage = computed(() => props.workspace.role !== 'member');
const liquid = computed(() => props.accounts.filter((a) => a.is_liquid));
const setAside = computed(() =>
    [
        { amount: props.reserved, use: 'para metas' },
        { amount: props.reservedForCards, use: 'para pagar tarjetas' },
    ]
        .filter((s) => compareMoney(s.amount, '0.00') > 0)
        .map((s) => `${formatMoney(s.amount)} ${s.use}`),
);
const attention = computed(() => attentionItems(props));
const total = computed(() => formatMoney(props.available).split('.'));
</script>

<template>
    <AppLayout
        :title="isFamily ? 'Dinero del hogar' : 'Dinero disponible'"
        :workspace="workspace"
        section="home"
        :spent-percent="spentPercent === null ? null : Number(spentPercent)"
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

        <div v-if="!accounts.length" class="max-w-[560px] pt-5">
            <template v-if="canManage">
                <p>Agrega dónde está {{ isFamily ? 'el dinero del hogar' : 'tu dinero' }} y cuánto hay hoy.</p>
                <Link :href="`/w/${workspace.id}/accounts`" class="btn-primary mt-5">Agregar la primera cuenta</Link>
            </template>
            <p v-else>Quien administra el hogar todavía no agrega el fondo.</p>
            <TodayChores v-if="chores?.started" :chores="chores" :base="base" :today="today" />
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
                <section v-if="attention.length" class="mt-6">
                    <h2 class="section-title">Necesita tu atención</h2>
                    <ul>
                        <li v-for="item in attention" :key="`${item.title} ${item.detail}`">
                            <Link :href="`${base}/${item.path}`" class="row group">
                                <span class="min-w-0 wrap-anywhere">
                                    <span
                                        class="block font-semibold group-hover:underline"
                                        :class="{ 'text-out': item.urgent }"
                                        >{{ item.title }}</span
                                    >
                                    <span class="text-[15px] text-muted tabular-nums">{{ item.detail }}</span>
                                </span>
                                <span v-if="item.amount" class="amount">{{ item.amount }}</span>
                            </Link>
                        </li>
                    </ul>
                </section>
                <TodayChores v-if="chores?.started" :chores="chores" :base="base" :today="today" />
            </div>
            <div>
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
        </div>
    </AppLayout>
</template>
