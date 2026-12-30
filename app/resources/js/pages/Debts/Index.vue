<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import DebtRow from '@/components/DebtRow.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { inCurrency } from '@/lib/bills';
import { isPaid } from '@/lib/debts';
import { formatMoney, sumMoney } from '@/lib/money';
import type { Debt, Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace; debts: Debt[]; canManage: boolean; today: string }>();

const base = computed(() => `/w/${props.workspace.id}`);
const isFamily = computed(() => props.workspace.kind === 'family');
const open = computed(() => props.debts.filter((d) => !isPaid(d)));
const owed = computed(() => open.value.filter((d) => d.direction === 'owed'));
const lent = computed(() => open.value.filter((d) => d.direction === 'lent'));
const paid = computed(() => props.debts.filter(isPaid));
const totals = computed(() =>
    ['MXN', 'USD']
        .map((currency) => ({ currency, list: owed.value.filter((d) => d.currency === currency) }))
        .filter((t) => t.list.length)
        .map((t) => ({ currency: t.currency, amount: sumMoney(t.list.map((d) => d.balance)) })),
);
const main = computed(() => (totals.value[0] ? formatMoney(totals.value[0].amount).split('.') : []));
</script>

<template>
    <AppLayout title="Deudas y préstamos" :workspace="workspace" section="plan" :back="`${base}/plan`">
        <template #hero>
            <div v-if="totals.length" class="mt-4">
                <p class="font-semibold">{{ isFamily ? 'El hogar debe' : 'Debes' }}</p>
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,8vw,92px)]"
                >
                    {{ main[0]
                    }}<small class="text-[0.5em] tracking-normal"
                        >.{{ main[1] }}{{ totals[0]!.currency === 'USD' ? ' USD' : '' }}</small
                    >
                </p>
                <p v-if="totals[1]" class="mt-2 font-semibold">Y {{ inCurrency(totals[1].amount, 'USD') }} aparte.</p>
            </div>
            <p v-else class="mt-4 max-w-[560px] text-[24px] leading-tight font-extrabold">
                {{ paid.length ? 'No hay deudas por pagar.' : 'Aún no hay deudas anotadas.' }}
            </p>
        </template>

        <div class="columns">
            <section class="pt-6">
                <template v-if="owed.length">
                    <h2 class="section-title">{{ isFamily ? 'Lo que debe el hogar' : 'Lo que debes' }}</h2>
                    <ul>
                        <DebtRow v-for="d in owed" :key="d.id" :debt="d" :href="`${base}/debts/${d.id}`" />
                    </ul>
                </template>
                <p v-else>
                    Anota un crédito, un préstamo o lo que te prestó alguien. Verás cuánto falta y cuánto se va en
                    intereses.
                </p>
                <template v-if="canManage">
                    <Link :href="`${base}/debts/create`" class="btn-primary mt-6">Agregar una deuda</Link>
                    <Link :href="`${base}/debts/create?direction=lent`" class="link mt-1.5"
                        >Anotar algo que presté</Link
                    >
                </template>
            </section>
            <div class="pt-3 md:pt-6">
                <section v-if="lent.length" class="mb-9 max-md:pt-6">
                    <h2 class="section-title">Lo que te deben</h2>
                    <ul>
                        <DebtRow v-for="d in lent" :key="d.id" :debt="d" :href="`${base}/debts/${d.id}`" />
                    </ul>
                </section>
                <section v-if="paid.length" class="max-md:pt-6">
                    <h2 class="section-title">Terminadas</h2>
                    <ul>
                        <li v-for="d in paid" :key="d.id">
                            <Link :href="`${base}/debts/${d.id}`" class="row group">
                                <span class="min-w-0 font-semibold wrap-anywhere group-hover:underline">{{
                                    d.name
                                }}</span>
                                <span class="amount text-muted">{{ inCurrency(d.principal, d.currency) }}</span>
                            </Link>
                        </li>
                    </ul>
                </section>
            </div>
        </div>
    </AppLayout>
</template>
