<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import AmountField from '@/components/AmountField.vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { cadenceOf, cadences, inCurrency } from '@/lib/bills';
import { parseMoney } from '@/lib/money';
import { editableAmount, useMoneyForm } from '@/lib/moneyForm';
import type { Account, Debt, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    debt: Debt | null;
    direction: Debt['direction'];
    accounts: Account[];
    today: string;
    newId: string;
}>();

const base = `/w/${props.workspace.id}/debts`;
const d = props.debt;
const plan = d?.installment;
const url = d ? `${base}/${d.id}` : base;
const isOwed = props.direction === 'owed';
const accounts = props.accounts.map((a) => ({ value: a.id, label: a.name }));
const moved = ref('no');
const pesos = ref('');
const repeats = ref(plan ? 'yes' : 'no');
const cadence = ref(plan ? cadenceOf(plan) : 'monthly:1');
const installment = ref(editableAmount(plan?.amount));
const form = useForm({
    id: d?.id ?? props.newId,
    name: d?.name ?? '',
    direction: props.direction,
    currency: d?.currency ?? 'MXN',
    amount: '',
    account: accounts[0]?.value ?? '',
    pesos: '0',
    date: props.today,
    has_installment: false,
    installment_amount: '0',
    frequency: 'monthly',
    interval: 1,
    next_on: plan?.next_on ?? props.today,
});
const { amount, failure, send } = useMoneyForm(form, editableAmount(d?.principal));
const amountField = ref<InstanceType<typeof AmountField>>();
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const cancellation = useForm({});
const error = computed(
    () => failure.value || { ...form.errors, ...cancellation.errors }['debt' as keyof typeof form.errors],
);
const needsPesos = computed(() => moved.value === 'yes' && form.currency !== 'MXN');
const amountLabel = computed(() => {
    if (moved.value === 'yes') return isOwed ? '¿Cuánto te prestaron?' : '¿Cuánto prestaste?';
    return isOwed ? '¿Cuánto debes hoy, sin intereses?' : '¿Cuánto te deben hoy?';
});
form.transform((data) => ({ ...data, account: !d && moved.value === 'yes' ? data.account : '' }));

function submit() {
    form.clearErrors();
    if (repeats.value === 'yes' && !parseMoney(installment.value)) {
        form.setError('installment_amount', 'Revisa el monto de la cuota.');
        return;
    }
    const [frequency, interval] = cadence.value.split(':');
    form.frequency = frequency!;
    form.interval = Number(interval);
    form.has_installment = repeats.value === 'yes';
    form.pesos = needsPesos.value ? (parseMoney(pesos.value) ?? '0') : '0';
    form.installment_amount = form.has_installment ? (parseMoney(installment.value) ?? '0') : '0';
    if (!send(d ? 'put' : 'post', url)) amountField.value?.focus();
}
</script>

<template>
    <AppLayout
        :title="d ? `Editar ${d.name}` : isOwed ? 'Agregar una deuda' : 'Anotar un préstamo'"
        :workspace="workspace"
        section="plan"
        :back="url"
        focused
    >
        <template v-if="!d" #hero>
            <AmountField
                ref="amountField"
                v-model="amount"
                form="debt"
                :currency="form.currency"
                :label="amountLabel"
                :error="form.errors.amount"
            />
        </template>
        <form id="debt" class="columns" @submit.prevent="submit">
            <div class="grid content-start gap-6 pt-6">
                <TextField
                    v-model="form.name"
                    :label="isOwed ? '¿De qué o con quién es?' : '¿A quién?'"
                    maxlength="60"
                    required
                    :placeholder="isOwed ? 'Crédito del coche' : 'Un amigo'"
                    :error="form.errors.name"
                />
                <template v-if="!d">
                    <ChoiceGroup
                        v-model="form.currency"
                        label="¿En qué moneda?"
                        :options="[
                            { value: 'MXN', label: 'Pesos' },
                            { value: 'USD', label: 'Dólares' },
                        ]"
                    />
                    <ChoiceGroup
                        v-if="accounts.length"
                        v-model="moved"
                        :label="
                            isOwed ? '¿El dinero entró a una de tus cuentas?' : '¿El dinero sale de una de tus cuentas?'
                        "
                        :options="[
                            { value: 'no', label: isOwed ? 'No, ya la debía' : 'No, fue antes' },
                            { value: 'yes', label: 'Sí' },
                        ]"
                    />
                    <template v-if="moved === 'yes'">
                        <ChoiceGroup
                            v-model="form.account"
                            :label="isOwed ? '¿A cuál entró?' : '¿De cuál sale?'"
                            :options="accounts"
                            :error="form.errors.account"
                        />
                        <TextField
                            v-if="needsPesos"
                            v-model="pesos"
                            :label="isOwed ? '¿Cuántos pesos entraron?' : '¿Cuántos pesos salieron?'"
                            inputmode="decimal"
                            autocomplete="off"
                            :error="form.errors.pesos"
                        />
                    </template>
                    <TextField
                        v-model="form.date"
                        :label="moved === 'yes' ? 'Fecha' : '¿De qué fecha es ese saldo?'"
                        type="date"
                        :max="today"
                        required
                        :hint="moved === 'yes' ? undefined : 'Los pagos anteriores a esta fecha ya van descontados.'"
                        :error="form.errors.date"
                    />
                </template>
            </div>
            <div class="mt-6 grid content-start gap-6 max-md:pb-6">
                <template v-if="isOwed">
                    <ChoiceGroup
                        v-model="repeats"
                        label="¿Te recordamos la cuota?"
                        :options="[
                            { value: 'no', label: 'No' },
                            { value: 'yes', label: 'Sí' },
                        ]"
                    />
                    <template v-if="repeats === 'yes'">
                        <TextField
                            v-model="installment"
                            :label="`¿De cuánto es la cuota, en ${form.currency === 'MXN' ? 'pesos' : 'dólares'}?`"
                            inputmode="decimal"
                            autocomplete="off"
                            hint="Completa, con intereses."
                            :error="form.errors.installment_amount"
                        />
                        <ChoiceGroup v-model="cadence" label="¿Cada cuándo?" :options="cadences" />
                        <TextField
                            v-model="form.next_on"
                            label="¿Cuándo vence la siguiente?"
                            type="date"
                            required
                            :error="form.errors.next_on"
                        />
                    </template>
                </template>
                <button v-if="d" type="button" class="link justify-self-start text-out" @click="dialog?.open()">
                    {{ isOwed ? 'Anular esta deuda' : 'Anular este préstamo' }}
                </button>
                <SaveBar label="Guardar" :processing="form.processing" :error="error" />
            </div>
        </form>
        <ConfirmDialog
            v-if="d"
            ref="dialog"
            :title="`¿Anular ${d.name}?`"
            action="Sí, anular"
            @confirm="cancellation.delete(url)"
        >
            Úsalo solo si la anotaste por error. Dejará de contar {{ inCurrency(d.principal, d.currency) }} y, si el
            dinero pasó por una cuenta, su saldo vuelve a como estaba.
        </ConfirmDialog>
    </AppLayout>
</template>
