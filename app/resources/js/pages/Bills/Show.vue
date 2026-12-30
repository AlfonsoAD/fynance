<script setup lang="ts">
import { Link, router, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import AmountField from '@/components/AmountField.vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { dueNote, inCurrency } from '@/lib/bills';
import { shortDate } from '@/lib/dates';
import { heldChoices } from '@/lib/goals';
import { compareMoney, formatMoney, parseMoney } from '@/lib/money';
import { editableAmount, useMoneyForm } from '@/lib/moneyForm';
import type { Account, BillPayment, GoalOption, Movement, Occurrence, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    occurrence: Occurrence;
    payments: BillPayment[];
    candidates: Movement[];
    accounts: Account[];
    lastUsed: string | null;
    goals: GoalOption[];
    canManage: boolean;
    today: string;
    requestKey: string;
}>();

const base = `/w/${props.workspace.id}`;
const o = props.occurrence;
const url = `${base}/due/${o.id}`;
const isDollars = o.currency !== 'MXN';
const settled = o.skipped || compareMoney(o.remaining, '0.00') <= 0;
const mode = ref<'pay' | 'link'>('pay');
const covers = ref('all');
const linked = ref('');
const accounts = props.accounts.map((a) => ({ value: a.id, label: a.name }));

const form = useForm({
    key: props.requestKey,
    amount: '',
    applied: '0',
    settles: false,
    account: accounts.find((a) => a.value === props.lastUsed)?.value ?? accounts[0]?.value ?? '',
    goal: '',
    date: props.today,
});
const goals = heldChoices(props.goals);
const link = useForm({ movement: '', applied: '0', settles: false });
const { amount, failure, send } = useMoneyForm(form, isDollars ? '' : editableAmount(o.remaining));
const dollars = ref(editableAmount(o.remaining));
const amountField = ref<InstanceType<typeof AmountField>>();
const dialog = ref<InstanceType<typeof ConfirmDialog>>();

const spent = computed(() =>
    mode.value === 'pay'
        ? parseMoney(amount.value)
        : (props.candidates.find((c) => c.id === linked.value)?.amount ?? null),
);
const isShort = computed(() => !isDollars && spent.value !== null && compareMoney(spent.value, o.remaining) < 0);
const errors = computed(() => ({ ...form.errors, ...link.errors }) as Record<string, string>);

function submit() {
    form.settles = link.settles = isShort.value && covers.value === 'all';
    if (isDollars) {
        const applied = parseMoney(dollars.value);
        if (!applied) {
            form.setError('applied', 'Escribe cuántos dólares cubriste.');
            return;
        }
        form.applied = link.applied = applied;
    }
    if (mode.value === 'pay') {
        if (!send('post', `${url}/pay`)) amountField.value?.focus();
        return;
    }
    link.movement = linked.value;
    link.post(`${url}/link`);
}
</script>

<template>
    <AppLayout :title="o.name" :workspace="workspace" section="plan" :back="`${base}/bills`" focused>
        <template #hero>
            <p class="mt-1 font-semibold">
                {{ inCurrency(o.amount, o.currency) }} ·
                {{ o.skipped ? 'Esta vez no se paga' : settled ? 'Pagado' : dueNote(o, today) }}
            </p>
            <AmountField
                v-if="!settled && accounts.length && mode === 'pay'"
                ref="amountField"
                v-model="amount"
                form="payment"
                :label="isDollars ? '¿Cuántos pesos pagaste?' : '¿Cuánto pagaste?'"
                :error="errors.amount"
            />
        </template>

        <section v-if="payments.length" class="max-w-[640px] pt-7">
            <h2 class="section-title">Lo que ya pagaste</h2>
            <ul>
                <li v-for="p in payments" :key="p.id" class="row">
                    <Link :href="`${base}/movements/${p.movement_id}`" class="group min-w-0">
                        <span class="block font-semibold group-hover:underline">{{ formatMoney(p.amount) }}</span>
                        <span class="text-[15px] text-muted"
                            >{{ shortDate(p.occurred_on, today) }} · {{ p.account
                            }}{{ isDollars ? ` · Cubrió ${inCurrency(p.applied, o.currency)}` : '' }}</span
                        >
                    </Link>
                    <button
                        type="button"
                        class="link"
                        :aria-label="`Desvincular ${formatMoney(p.amount)}`"
                        @click="router.post(`${url}/payments/${p.id}/unlink`)"
                    >
                        Desvincular
                    </button>
                </li>
            </ul>
        </section>

        <div v-if="!accounts.length" class="pt-6">
            <p>Primero agrega la cuenta con la que pagas.</p>
            <Link :href="`${base}/accounts`" class="btn-primary mt-5 max-w-[560px]">Ver cuentas</Link>
        </div>
        <form v-else-if="!settled" id="payment" class="columns" @submit.prevent="submit">
            <div class="grid content-start gap-6 pt-6">
                <ChoiceGroup
                    v-if="candidates.length"
                    v-model="mode"
                    label="¿Ya lo tenías registrado?"
                    :options="[
                        { value: 'pay', label: 'No, registrarlo' },
                        { value: 'link', label: 'Sí, está en mis gastos' },
                    ]"
                />
                <ChoiceGroup
                    v-if="mode === 'pay'"
                    v-model="form.account"
                    label="¿Con qué pagaste?"
                    :options="accounts"
                    :error="errors.account"
                />
                <fieldset v-else>
                    <legend class="font-extrabold">¿Cuál gasto es?</legend>
                    <label
                        v-for="c in candidates"
                        :key="c.id"
                        class="row cursor-pointer has-checked:font-extrabold has-focus-visible:outline-3 has-focus-visible:outline-ink"
                    >
                        <span class="flex min-w-0 items-center gap-3">
                            <input
                                @change="link.clearErrors()"
                                v-model="linked"
                                type="radio"
                                name="movement"
                                :value="c.id"
                                class="size-5 accent-ink"
                            />
                            <span class="min-w-0 wrap-anywhere">
                                <span class="block">{{ c.debit_name }}</span>
                                <span class="text-[15px] font-normal text-muted">{{
                                    [shortDate(c.occurred_on, today), c.credit_name, c.memo].filter(Boolean).join(' · ')
                                }}</span>
                            </span>
                        </span>
                        <span class="amount">{{ formatMoney(c.amount) }}</span>
                    </label>
                    <p v-if="errors.movement" role="alert" class="mt-2 font-semibold text-out">{{ errors.movement }}</p>
                </fieldset>
            </div>
            <div class="mt-6 grid content-start gap-6 max-md:pb-6">
                <TextField
                    v-if="isDollars"
                    v-model="dollars"
                    label="¿Cuántos dólares cubriste?"
                    inputmode="decimal"
                    autocomplete="off"
                    :hint="`Faltan ${inCurrency(o.remaining, o.currency)}.`"
                    :error="errors.applied"
                />
                <ChoiceGroup
                    v-if="isShort"
                    v-model="covers"
                    :label="`Es menos de ${formatMoney(o.remaining)}. ¿Quedó pagado?`"
                    :options="[
                        { value: 'all', label: 'Sí, salió en eso' },
                        { value: 'part', label: 'No, falta el resto' },
                    ]"
                />
                <ChoiceGroup
                    v-if="mode === 'pay' && goals.length"
                    v-model="form.goal"
                    label="¿Usas dinero de una meta?"
                    :options="[{ value: '', label: 'No' }, ...goals]"
                    :error="errors.goal"
                />
                <TextField
                    v-if="mode === 'pay'"
                    v-model="form.date"
                    label="Fecha"
                    type="date"
                    :max="today"
                    required
                    :error="errors.date"
                />
                <button
                    v-if="canManage && !payments.length"
                    type="button"
                    class="link justify-self-start"
                    @click="dialog?.open()"
                >
                    Esta vez no se paga
                </button>
                <SaveBar
                    :label="mode === 'pay' ? 'Registrar pago' : 'Usar este gasto'"
                    :processing="form.processing || link.processing"
                    :error="failure || errors.payment"
                />
            </div>
        </form>
        <ConfirmDialog
            ref="dialog"
            title="¿Omitir este pago?"
            action="Sí, omitir"
            @confirm="router.post(`${url}/skip`)"
        >
            Solo se quita esta fecha. Las siguientes seguirán apareciendo.
        </ConfirmDialog>
    </AppLayout>
</template>
