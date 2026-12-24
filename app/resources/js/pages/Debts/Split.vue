<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import AmountField from '@/components/AmountField.vue';
import SaveBar from '@/components/SaveBar.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { inCurrency } from '@/lib/bills';
import { longDate } from '@/lib/dates';
import { compareMoney, parseMoney, subtractMoney } from '@/lib/money';
import { editableAmount, useMoneyForm } from '@/lib/moneyForm';
import type { Debt, DebtPayment, Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace; debt: Debt; payment: DebtPayment; today: string }>();

const url = `/w/${props.workspace.id}/debts/${props.debt.id}`;
const form = useForm({ amount: '' });
const { amount, failure, send } = useMoneyForm(form, editableAmount(props.payment.interest));
const amountField = ref<InstanceType<typeof AmountField>>();
const errors = computed(() => form.errors as Record<string, string>);
const principal = computed(() => {
    const interest = parseMoney(amount.value);
    if (interest === null || interest.startsWith('-') || compareMoney(interest, props.payment.total) > 0) return null;
    return subtractMoney(props.payment.total, interest);
});

function submit() {
    if (!send('put', `${url}/payments/${props.payment.id}`)) amountField.value?.focus();
}
</script>

<template>
    <AppLayout title="Separar intereses" :workspace="workspace" section="home" :back="url" focused>
        <template #hero>
            <AmountField
                ref="amountField"
                v-model="amount"
                form="split"
                :currency="debt.currency"
                label="¿Cuánto fue de intereses y comisiones?"
                :error="errors.amount || errors.interest"
            />
        </template>
        <form id="split" class="max-w-[560px] pt-6" @submit.prevent="submit">
            <dl>
                <div class="flex justify-between gap-5 border-b border-line py-3.5">
                    <dt class="text-muted">{{ longDate(payment.occurred_on, today) }}</dt>
                    <dd class="font-semibold tabular-nums">{{ inCurrency(payment.total, debt.currency) }}</dd>
                </div>
                <div class="flex justify-between gap-5 border-b border-line py-3.5">
                    <dt class="text-muted">Baja la deuda</dt>
                    <dd class="font-semibold tabular-nums">
                        {{ principal ? inCurrency(principal, debt.currency) : 'Falta el monto' }}
                    </dd>
                </div>
            </dl>
            <p class="py-4 text-[15px] text-muted">Si no hubo intereses, escribe 0.</p>
            <SaveBar label="Guardar intereses" :processing="form.processing" :error="failure || errors.payment" />
        </form>
    </AppLayout>
</template>
