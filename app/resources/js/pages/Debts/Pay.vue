<script setup lang="ts">
import { Link, router, useForm } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import AmountField from '@/components/AmountField.vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { inCurrency } from '@/lib/bills';
import { dayMonth } from '@/lib/dates';
import { compareMoney, parseMoney, subtractMoney } from '@/lib/money';
import { editableAmount, useMoneyForm } from '@/lib/moneyForm';
import type { Account, Debt, DebtPayment, Occurrence, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    debt: Debt;
    dues: Occurrence[];
    accounts: Account[];
    last: DebtPayment | null;
    canManage: boolean;
    today: string;
    requestKey: string;
}>();

const base = `/w/${props.workspace.id}`;
const d = props.debt;
const url = `${base}/debts/${d.id}`;
const isOwed = d.direction === 'owed';
const isDollars = d.currency !== 'MXN';
const accounts = props.accounts.map((a) => ({ value: a.id, label: a.name }));
const asked = new URLSearchParams(typeof window === 'undefined' ? '' : window.location.search).get('due');
const firstDue = props.dues.find((o) => o.id === asked) ?? props.dues[0];

function lastSplit() {
    if (!props.last) return '';
    if (props.last.interest === null) return 'unknown';
    return compareMoney(props.last.interest, '0.00') > 0 ? 'known' : 'none';
}

const split = ref(lastSplit());
const splitError = ref('');
const interest = ref('');
const form = useForm({
    key: props.requestKey,
    amount: '',
    total: '0',
    interest: null as string | null,
    account: accounts.find((a) => a.label === props.last?.account)?.value ?? accounts[0]?.value ?? '',
    due: firstDue?.id ?? '',
    date: props.today,
});
const { amount, failure, send } = useMoneyForm(form, isDollars ? '' : editableAmount(firstDue?.remaining));
const dollars = ref(isDollars ? editableAmount(firstDue?.remaining) : '');
const amountField = ref<InstanceType<typeof AmountField>>();
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const due = computed(() => props.dues.find((o) => o.id === form.due));
watch(split, () => {
    splitError.value = '';
    form.clearErrors('interest');
});

const outcome = computed(() => {
    const total = parseMoney(isDollars ? dollars.value : amount.value);
    const known = split.value === 'none' ? '0.00' : split.value === 'known' ? parseMoney(interest.value) : null;
    if (!total || split.value === '') return '';
    if (split.value === 'unknown')
        return `El saldo seguirá en ${inCurrency(d.balance, d.currency)} hasta que separes los intereses.`;
    if (known === null || compareMoney(known, total) > 0) return '';
    const left = subtractMoney(d.balance, subtractMoney(total, known));
    return left.startsWith('-')
        ? ''
        : `${isOwed ? 'Tu deuda baja' : 'Lo que te deben baja'} a ${inCurrency(left, d.currency)}.`;
});

function submit() {
    form.clearErrors();
    if (split.value === '') {
        splitError.value = 'Elige una opción. Si no lo sabes, puedes separarlos después.';
        return;
    }
    if (split.value === 'known' && !parseMoney(interest.value)) {
        form.setError('interest', 'Escribe cuánto fue de intereses.');
        return;
    }
    form.interest = split.value === 'unknown' ? null : split.value === 'none' ? '0' : parseMoney(interest.value);
    form.total = isDollars ? (parseMoney(dollars.value) ?? '0') : '0';
    if (!send('post', `${url}/payments`)) amountField.value?.focus();
}
</script>

<template>
    <AppLayout
        :title="isOwed ? `Pagar ${d.name}` : `Pago de ${d.name}`"
        :workspace="workspace"
        section="plan"
        :back="url"
        focused
    >
        <template #hero>
            <AmountField
                v-if="accounts.length"
                ref="amountField"
                v-model="amount"
                form="payment"
                :label="
                    isDollars
                        ? isOwed
                            ? '¿Cuántos pesos pagaste?'
                            : '¿Cuántos pesos recibiste?'
                        : isOwed
                          ? '¿Cuánto pagaste en total?'
                          : '¿Cuánto te pagaron en total?'
                "
                :error="form.errors.amount"
            />
        </template>
        <div v-if="!accounts.length" class="pt-6">
            <p>Primero agrega la cuenta con la que pagas.</p>
            <Link :href="`${base}/accounts`" class="btn-primary mt-5 max-w-[560px]">Ver cuentas</Link>
        </div>
        <form v-else id="payment" class="columns" @submit.prevent="submit">
            <div class="grid content-start gap-6 pt-6">
                <TextField
                    v-if="isDollars"
                    v-model="dollars"
                    label="¿Cuántos dólares cubrió?"
                    inputmode="decimal"
                    autocomplete="off"
                    :error="form.errors.total"
                />
                <ChoiceGroup
                    v-model="split"
                    label="¿Cuánto fue de intereses?"
                    :options="[
                        { value: 'none', label: 'Nada' },
                        { value: 'known', label: 'Sé cuánto' },
                        { value: 'unknown', label: 'Todavía no sé' },
                    ]"
                    :error="splitError || (split === 'known' ? '' : form.errors.interest)"
                />
                <TextField
                    v-if="split === 'known'"
                    v-model="interest"
                    :label="`Intereses y comisiones, en ${isDollars ? 'dólares' : 'pesos'}`"
                    inputmode="decimal"
                    autocomplete="off"
                    hint="Viene en tu estado de cuenta."
                    :error="form.errors.interest"
                />
                <p v-if="outcome" role="status" class="font-semibold tabular-nums">{{ outcome }}</p>
            </div>
            <div class="mt-6 grid content-start gap-6 max-md:pb-6">
                <ChoiceGroup
                    v-model="form.account"
                    :label="isOwed ? '¿Con qué pagaste?' : '¿A dónde entró?'"
                    :options="accounts"
                    :error="form.errors.account"
                />
                <div v-if="dues.length">
                    <ChoiceGroup
                        v-model="form.due"
                        label="¿Es una de tus cuotas?"
                        :options="[
                            ...dues.map((o) => ({ value: o.id, label: `La del ${dayMonth(o.due_on)}` })),
                            { value: '', label: 'No, es un pago aparte' },
                        ]"
                        :error="form.errors.due"
                    />
                    <button
                        v-if="canManage && due && compareMoney(due.paid, '0.00') === 0"
                        type="button"
                        class="link mt-1.5"
                        @click="dialog?.open()"
                    >
                        Esa cuota no se paga
                    </button>
                </div>
                <TextField
                    v-model="form.date"
                    label="Fecha"
                    type="date"
                    :min="d.started_on"
                    :max="today"
                    required
                    :error="form.errors.date"
                />
                <SaveBar
                    label="Registrar pago"
                    :processing="form.processing"
                    :error="failure || (form.errors as Record<string, string>).payment"
                />
            </div>
        </form>
        <ConfirmDialog
            ref="dialog"
            title="¿Omitir esta cuota?"
            action="Sí, omitir"
            @confirm="router.post(`${base}/due/${form.due}/skip`)"
        >
            Solo se quita esta fecha. Tu deuda no cambia y las siguientes cuotas seguirán apareciendo.
        </ConfirmDialog>
    </AppLayout>
</template>
