<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { longDate } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import { describe, historyUrl } from '@/lib/movements';
import type { Movement, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    movement: Movement;
    canChange: boolean;
    today: string;
    requestKey: string;
}>();
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const base = `/w/${props.workspace.id}`;
const info = computed(() => describe(props.movement));
const form = useForm({ key: props.requestKey, reason: '' });
const error = computed(() => (form.errors as Record<string, string>).movement);
const color = computed(() =>
    props.movement.canceled
        ? 'text-muted line-through'
        : { in: 'text-in', out: 'text-out', neutral: '' }[info.value.flow],
);

const rows = computed(() => {
    const m = props.movement;
    const account = {
        expense: ['Pagado con', m.credit_name],
        income: ['Entró a', m.debit_name],
        debt_payment: ['Pagado con', m.credit_name],
        interest_paid: ['Pagado con', m.credit_name],
        loan_given: ['Salió de', m.credit_name],
        debt_collection: ['Entró a', m.debit_name],
        interest_earned: ['Entró a', m.debit_name],
        loan_received: ['Entró a', m.debit_name],
        refund: ['Volvió a', m.debit_name],
        opening: ['Cuenta', info.value.detail],
        adjustment: ['Cuenta', info.value.detail],
    }[m.kind];
    return [
        ['Fecha', longDate(m.occurred_on, props.today)],
        ...(account
            ? [account]
            : [
                  ['Sale de', m.credit_name],
                  ['Entra a', m.debit_name],
              ]),
        ...(m.concept ? [['Detalle', m.concept]] : []),
        ...(m.goal ? [['Meta', m.goal]] : []),
        ...(props.workspace.kind === 'family' ? [['Registró', m.author]] : []),
        ...(m.memo ? [['Nota', m.memo]] : []),
        ...(m.cancel_reason ? [['Motivo de anulación', m.cancel_reason]] : []),
    ] as [string, string][];
});

const refundUrl = computed(() => {
    const m = props.movement;
    return `${base}/movements/create?type=refund&category=${m.debit_id}&account=${m.credit_id}&amount=${m.amount}${m.concept_id ? `&concept=${m.concept_id}` : ''}${m.goal_id ? `&goal=${m.goal_id}` : ''}`;
});
const canRepeat = computed(
    () => !props.movement.canceled && ['expense', 'income', 'transfer', 'card_payment'].includes(props.movement.kind),
);
const cancel = () => form.post(`${base}/movements/${props.movement.id}/cancel`, { preserveScroll: true });
</script>

<template>
    <AppLayout :title="info.title" :workspace="workspace" section="history" :back="historyUrl(workspace.id)">
        <div class="max-w-[720px] pt-5">
            <p
                class="text-[clamp(40px,12vw,64px)] leading-tight font-extrabold tracking-[-0.03em] tabular-nums"
                :class="color"
            >
                {{ info.sign }}{{ formatMoney(movement.amount) }}
            </p>
            <p v-if="movement.replaced_by" class="mt-1 font-semibold">
                Se corrigió después.
                <Link :href="`${base}/movements/${movement.replaced_by}`" class="link">Ver el actual</Link>
            </p>
            <p v-else-if="movement.canceled" class="mt-1 font-semibold">Anulado. Ya no cuenta en tus saldos.</p>
            <p v-else-if="movement.replaces" class="mt-1">
                Es una corrección.
                <Link :href="`${base}/movements/${movement.replaces}`" class="link">Ver cómo estaba antes</Link>
            </p>
            <dl class="mt-3">
                <div
                    v-for="[label, value] in rows"
                    :key="label"
                    class="flex justify-between gap-5 border-b border-line py-3.5"
                >
                    <dt class="text-muted">{{ label }}</dt>
                    <dd class="min-w-0 text-right font-semibold wrap-anywhere">{{ value }}</dd>
                </div>
            </dl>
            <p v-if="error" role="alert" class="mt-4 font-semibold text-out">{{ error }}</p>
            <Link v-if="movement.household_id" :href="`/w/${movement.household_id}/contributions`" class="link mt-3"
                >Ver aportaciones</Link
            >
            <Link v-if="movement.debt_id" :href="`${base}/debts/${movement.debt_id}`" class="link mt-3"
                >Ver la deuda o el préstamo</Link
            >
            <div v-if="canChange || canRepeat" class="mt-3 flex flex-wrap gap-x-7">
                <Link v-if="canRepeat" :href="`${base}/movements/create?repeat=${movement.id}`" class="link"
                    >Repetir</Link
                >
                <Link v-if="canChange" :href="`${base}/movements/${movement.id}/edit`" class="link">Corregir</Link>
                <Link v-if="canChange && movement.kind === 'expense'" :href="refundUrl" class="link"
                    >Me devolvieron dinero</Link
                >
                <button
                    v-if="canChange"
                    type="button"
                    class="link text-out"
                    :disabled="form.processing"
                    @click="dialog?.open()"
                >
                    Anular
                </button>
            </div>
        </div>
        <ConfirmDialog ref="dialog" title="¿Anular este movimiento?" action="Sí, anular" @confirm="cancel">
            Dejará de contar en tus saldos, pero seguirá visible en el historial.
            <div class="mt-4"><TextField v-model="form.reason" label="Motivo (si quieres)" maxlength="200" /></div>
        </ConfirmDialog>
    </AppLayout>
</template>
