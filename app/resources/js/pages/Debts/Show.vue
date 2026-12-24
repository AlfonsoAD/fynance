<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { cadenceLabel, inCurrency } from '@/lib/bills';
import { dayMonth, shortDate } from '@/lib/dates';
import { isPaid } from '@/lib/debts';
import { compareMoney, formatMoney } from '@/lib/money';
import type { Debt, DebtPayment, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    debt: Debt;
    payments: DebtPayment[];
    canManage: boolean;
    userId: number;
    today: string;
}>();

const url = computed(() => `/w/${props.workspace.id}/debts/${props.debt.id}`);
const isOwed = computed(() => props.debt.direction === 'owed');
const paid = computed(() => isPaid(props.debt));
const total = computed(() => formatMoney(props.debt.balance).split('.'));
const selected = ref<DebtPayment>();
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const form = useForm({});
const canChange = (p: DebtPayment) => !props.debt.canceled && (props.canManage || p.author_id === props.userId);
const money = (amount: string) => inCurrency(amount, props.debt.currency);

const splitNote = (p: DebtPayment) =>
    p.principal === null
        ? 'Falta separar los intereses'
        : compareMoney(p.interest!, '0.00') > 0
          ? `${money(p.principal)} a la deuda y ${money(p.interest!)} de intereses`
          : `${money(p.principal)} a la deuda`;
const paymentNote = (p: DebtPayment) =>
    [
        shortDate(p.occurred_on, props.today),
        p.account,
        p.rate && `Dólar a ${formatMoney(p.rate)}`,
        props.workspace.kind === 'family' && p.author,
    ]
        .filter(Boolean)
        .join(' · ');

function ask(payment: DebtPayment) {
    selected.value = payment;
    dialog.value?.open();
}
</script>

<template>
    <AppLayout :title="debt.name" :workspace="workspace" section="home" :back="`/w/${workspace.id}/debts`">
        <template #hero>
            <div class="mt-4">
                <p class="font-semibold">
                    {{ debt.canceled ? 'Anulada' : paid ? '¡Terminada!' : isOwed ? 'Debes' : 'Te deben' }}
                </p>
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,8vw,92px)]"
                >
                    {{ total[0]
                    }}<small class="text-[0.5em] tracking-normal"
                        >.{{ total[1] }}{{ debt.currency === 'USD' ? ' USD' : '' }}</small
                    >
                </p>
                <p class="mt-2 font-semibold tabular-nums">de {{ money(debt.principal) }}, sin contar intereses</p>
            </div>
        </template>

        <div class="columns">
            <section class="pt-6">
                <div class="h-3 bg-wash" aria-hidden="true">
                    <div class="h-full bg-space" :style="{ width: `${debt.percent}%` }" />
                </div>
                <p v-if="debt.pending" class="mt-3 font-semibold">
                    {{
                        debt.pending === 1
                            ? 'Hay un pago sin separar intereses.'
                            : `Hay ${debt.pending} pagos sin separar intereses.`
                    }}
                    Cuando lo hagas, este saldo puede bajar.
                </p>
                <p v-if="compareMoney(debt.interest, '0.00') > 0" class="mt-3 tabular-nums">
                    {{ isOwed ? 'Has pagado' : 'Has ganado' }} {{ money(debt.interest) }} de intereses.
                </p>
                <p v-if="debt.installment" class="mt-3 tabular-nums">
                    Cuota de {{ money(debt.installment.amount) }}, {{ cadenceLabel(debt.installment).toLowerCase()
                    }}{{ debt.next_due ? `. Sigue el ${dayMonth(debt.next_due)}` : '' }}.
                </p>
                <Link v-if="!paid" :href="`${url}/payments/create`" class="btn-primary mt-6">{{
                    isOwed ? 'Registrar un pago' : 'Registrar lo que me pagaron'
                }}</Link>
                <Link v-if="canManage && !debt.canceled" :href="`${url}/edit`" class="link mt-1.5">Editar</Link>
            </section>
            <section class="pt-9 md:pt-6">
                <h2 class="section-title">Pagos</h2>
                <ul>
                    <li v-for="p in payments" :key="p.id" class="border-b border-line py-3.5">
                        <span class="flex items-baseline justify-between gap-4">
                            <span
                                class="min-w-0 font-semibold wrap-anywhere tabular-nums"
                                :class="{ 'text-out': p.principal === null }"
                                >{{ splitNote(p) }}</span
                            >
                            <span class="amount" :class="isOwed ? 'text-out' : 'text-in'"
                                >{{ isOwed ? '−' : '+' }}{{ formatMoney(p.pesos) }}</span
                            >
                        </span>
                        <span class="text-[15px] text-muted tabular-nums">{{ paymentNote(p) }}</span>
                        <span v-if="canChange(p)" class="flex flex-wrap gap-x-6">
                            <Link :href="`${url}/payments/${p.id}/edit`" class="link">{{
                                p.principal === null ? 'Separar intereses' : 'Corregir intereses'
                            }}</Link>
                            <button
                                type="button"
                                class="link text-out"
                                :disabled="form.processing"
                                :aria-label="`Anular pago de ${formatMoney(p.pesos)}`"
                                @click="ask(p)"
                            >
                                Anular
                            </button>
                        </span>
                    </li>
                </ul>
                <p v-if="!payments.length" class="pt-3">Aún no hay pagos.</p>
                <p
                    v-if="(form.errors as Record<string, string>).payment"
                    role="alert"
                    class="mt-3 font-semibold text-out"
                >
                    {{ (form.errors as Record<string, string>).payment }}
                </p>
            </section>
        </div>
        <ConfirmDialog
            ref="dialog"
            title="¿Anular este pago?"
            action="Sí, anular"
            @confirm="form.delete(`${url}/payments/${selected!.id}`, { preserveScroll: true })"
        >
            <template v-if="selected">
                {{ formatMoney(selected.pesos) }}
                {{ isOwed ? `vuelven a ${selected.account}` : `salen de ${selected.account}` }} y el saldo vuelve a como
                estaba. Seguirá visible en el historial.
            </template>
        </ConfirmDialog>
    </AppLayout>
</template>
